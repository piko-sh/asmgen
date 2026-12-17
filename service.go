// Copyright 2026 PolitePixels Limited
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// This project stands against fascism, authoritarianism, and all forms of
// oppression. We built this to empower people, not to enable those who would
// strip others of their rights and dignity.

package asmgen

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/build/constraint"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

const (
	// missingFileMarker is the OnDisk text of a mismatch for a file that does not exist.
	missingFileMarker = "<file does not exist>"

	// generatedContentMarker is the Generated text of a mismatch for a missing file.
	generatedContentMarker = "(generated content)"

	// endOfFileMarker is the OnDisk or Generated text of a mismatch where one file ends
	// before the other.
	endOfFileMarker = "<end of file>"

	// buildDirectivePrefix opens the build constraint line of every generated .s file.
	buildDirectivePrefix = "//go:build "

	// constraintConjunction joins a group's build constraint to the architecture's.
	constraintConjunction = "&&"
)

// Mismatch describes the first line at which a generated file differs from the file on
// disk.
type Mismatch struct {
	// File is the path to the file with the mismatch.
	File string

	// OnDisk is the line currently on disk at the mismatch point.
	OnDisk string

	// Generated is the line the generator produces at the mismatch point.
	Generated string

	// Line is the one-based line number of the first difference.
	Line int
}

// RenderedFile is one fully generated output file ready to inspect, write or validate.
type RenderedFile struct {
	// Path is the output path relative to the project root.
	Path string

	// Data is the complete generated file content.
	Data []byte
}

// String formats the mismatch for human-readable CI diagnostics.
//
// Returns string which describes the file, line, on-disk line and generated line.
func (m Mismatch) String() string {
	return fmt.Sprintf("%s:%d: on disk %q, generated %q", m.File, m.Line, m.OnDisk, m.Generated)
}

// RenderFiles validates the inputs and renders assembly, headers and Go files in memory.
//
// Input and option errors take precedence over cancellation. Rendering collects failures
// across files. Cancellation detected during assembly or before header generation
// discards earlier rendering failures.
//
// Takes architectures ([]A) which lists the target architectures.
// Takes groups ([]FileGroup[A]) which lists the assembly file groups.
// Takes headers ([]HeaderFile) which lists the headers to render.
// Takes goFiles ([]GoFile) which lists optional Go source files.
// Takes options (...Option) which configure the generated file header.
//
// Returns []RenderedFile which lists the outputs in generation order or is nil on error.
// Returns error which joins input or rendering failures or wraps ErrCancelled and the
// context's cause.
func RenderFiles[A ArchitecturePort](
	ctx context.Context,
	architectures []A,
	groups []FileGroup[A],
	headers []HeaderFile,
	goFiles []GoFile,
	options ...Option,
) ([]RenderedFile, error) {
	config, configErr := newGenerateConfig(options)
	targets, validationErr := validateAndResolveGeneration(architectures, groups, headers, goFiles)
	if err := errors.Join(configErr, validationErr); err != nil {
		return nil, err
	}
	files, assemblyErr := generateAssemblyFiles(ctx, architectures, targets, groups, config)
	if errors.Is(assemblyErr, ErrCancelled) {
		return nil, assemblyErr
	}
	if ctx.Err() != nil {
		return nil, cancelledError(ctx)
	}
	var failures []error
	if assemblyErr != nil {
		failures = append(failures, assemblyErr)
	}
	architecturePorts := toArchitecturePorts(architectures)
	for _, header := range headers {
		outputPath := filepath.Join(header.Dir, header.Name)
		data, err := emitGeneratedFile(header.Emit, header.EmitWithError, slices.Clone(architecturePorts))
		if err != nil {
			failures = append(failures, fmt.Errorf("generating header %s: %w", outputPath, err))
			continue
		}
		files = append(files, RenderedFile{Path: outputPath, Data: data})
	}
	for _, goFile := range goFiles {
		outputPath := filepath.Join(goFile.Dir, goFile.Name)
		data, err := emitGeneratedFile(goFile.Emit, goFile.EmitWithError, slices.Clone(architecturePorts))
		if err != nil {
			failures = append(failures, fmt.Errorf("generating Go file %s: %w", outputPath, err))
			continue
		}
		files = append(files, RenderedFile{Path: outputPath, Data: data})
	}
	if len(failures) > 0 {
		return nil, errors.Join(failures...)
	}
	return files, nil
}

// WriteFiles writes rendered files in order.
//
// A nil writer or duplicate cleaned path fails before the first write. A later failure
// leaves earlier writes in place.
//
// Takes writer (FileSystemWriterPort) which writes each rendered file.
// Takes files ([]RenderedFile) which are the files to write.
//
// Returns error which reports invalid input, the first write failure or cancellation
// wrapping ErrCancelled and the context's cause.
func WriteFiles(ctx context.Context, writer FileSystemWriterPort, files []RenderedFile) error {
	if writer == nil {
		return fmt.Errorf("%w: writer is nil", ErrInvalidOption)
	}
	if err := checkDuplicateRenderedPaths(files); err != nil {
		return err
	}
	for _, file := range files {
		if ctx.Err() != nil {
			return cancelledError(ctx)
		}
		if err := writer.WriteFile(ctx, file.Path, file.Data); err != nil {
			return fmt.Errorf("writing %s: %w", file.Path, err)
		}
	}
	return nil
}

// ValidateFiles compares rendered files with existing files in order.
//
// A nil reader or duplicate cleaned path fails before the first read. A missing file
// counts as a mismatch.
//
// Takes reader (FileSystemReaderPort) which reads existing files.
// Takes files ([]RenderedFile) which are the expected generated files.
//
// Returns []Mismatch which records the first difference per file or is nil on error.
// Returns error which reports invalid input, the first read failure or cancellation
// wrapping ErrCancelled and the context's cause.
func ValidateFiles(ctx context.Context, reader FileSystemReaderPort, files []RenderedFile) ([]Mismatch, error) {
	if reader == nil {
		return nil, fmt.Errorf("%w: reader is nil", ErrInvalidOption)
	}
	if err := checkDuplicateRenderedPaths(files); err != nil {
		return nil, err
	}
	var mismatches []Mismatch
	for _, file := range files {
		if ctx.Err() != nil {
			return nil, cancelledError(ctx)
		}
		mismatch, err := compareWithExisting(ctx, reader, file.Path, file.Data)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", file.Path, err)
		}
		if mismatch != nil {
			mismatches = append(mismatches, *mismatch)
		}
	}
	return mismatches, nil
}

// GenerateFiles renders all files before writing any output.
//
// Rendering failures leave existing files untouched. A write failure can leave earlier
// files updated.
//
// Takes writer (FileSystemWriterPort) which writes the generated files.
// Takes architectures ([]A) which lists the target architectures.
// Takes groups ([]FileGroup[A]) which lists the assembly file groups.
// Takes headers ([]HeaderFile) which lists the headers to render.
// Takes goFiles ([]GoFile) which lists optional Go source files.
// Takes options (...Option) which configure the generated file header.
//
// Returns error which reports invalid inputs, rendering or write failures, or
// cancellation wrapping ErrCancelled and the context's cause.
func GenerateFiles[A ArchitecturePort](
	ctx context.Context,
	writer FileSystemWriterPort,
	architectures []A,
	groups []FileGroup[A],
	headers []HeaderFile,
	goFiles []GoFile,
	options ...Option,
) error {
	files, err := RenderFiles(ctx, architectures, groups, headers, goFiles, options...)
	if err != nil {
		return err
	}
	return WriteFiles(ctx, writer, files)
}

// GenerateAndValidate renders the files in memory and compares them with existing files.
//
// Use the same options as GenerateFiles. Missing files count as mismatches.
//
// Takes reader (FileSystemReaderPort) which reads the existing files.
// Takes architectures ([]A) which lists the target architectures.
// Takes groups ([]FileGroup[A]) which lists the assembly file groups.
// Takes headers ([]HeaderFile) which lists the headers to render.
// Takes goFiles ([]GoFile) which lists optional Go source files.
// Takes options (...Option) which configure the generated file header.
//
// Returns []Mismatch which records the first difference per file or is nil on error.
// Returns error which reports invalid inputs, rendering or read failures, or cancellation
// wrapping ErrCancelled and the context's cause.
func GenerateAndValidate[A ArchitecturePort](
	ctx context.Context,
	reader FileSystemReaderPort,
	architectures []A,
	groups []FileGroup[A],
	headers []HeaderFile,
	goFiles []GoFile,
	options ...Option,
) ([]Mismatch, error) {
	files, err := RenderFiles(ctx, architectures, groups, headers, goFiles, options...)
	if err != nil {
		return nil, err
	}
	return ValidateFiles(ctx, reader, files)
}

// generateAssemblyFiles generates the .s file of every group for every architecture the
// group targets, reporting every failing file rather than only the first.
//
// Takes architectures ([]A) which lists the target architectures.
// Takes targets ([]resolvedTarget) which holds the resolved metadata per architecture.
// Takes groups ([]FileGroup[A]) which defines the handler file groups.
// Takes config (generateConfig) which is the resolved header configuration.
//
// Returns []RenderedFile which holds the generated assembly files.
// Returns error which joins the failure of every file that could not be generated, or
// wraps ErrCancelled alone when ctx ends first.
func generateAssemblyFiles[A ArchitecturePort](
	ctx context.Context,
	architectures []A,
	targets []resolvedTarget,
	groups []FileGroup[A],
	config generateConfig,
) ([]RenderedFile, error) {
	var files []RenderedFile
	var failures []error
	for _, group := range groups {
		for index, architecture := range architectures {
			target := targets[index]
			if !targetsArchitecture(group.Architectures, target.identifier) {
				continue
			}
			outputPath := assemblyPath(group, target.identifier)
			data, err := generateFileGroup(ctx, group, architecture, target, config)
			if errors.Is(err, ErrCancelled) {
				return nil, err
			}
			if err != nil {
				failures = append(failures, fmt.Errorf("generating %s: %w", outputPath, err))
				continue
			}
			files = append(files, RenderedFile{Path: outputPath, Data: data})
		}
	}
	if len(failures) > 0 {
		return nil, errors.Join(failures...)
	}
	return files, nil
}

// toArchitecturePorts widens a typed architecture list to the core port type that header
// and Go file emitters receive.
//
// Takes architectures ([]A) which lists the target architectures.
//
// Returns []ArchitecturePort which holds the same adapters.
func toArchitecturePorts[A ArchitecturePort](architectures []A) []ArchitecturePort {
	ports := make([]ArchitecturePort, len(architectures))
	for index, architecture := range architectures {
		ports[index] = architecture
	}
	return ports
}

// generateFileGroup produces the complete .s file content for a single file group and
// architecture.
//
// Takes group (FileGroup[A]) which defines the handler file group to generate.
// Takes architecture (A) which specifies the target architecture adapter.
// Takes target (resolvedTarget) which holds the resolved architecture metadata.
// Takes config (generateConfig) which supplies the generated-code marker and optional
// header.
//
// Returns []byte which contains the assembled file content.
// Returns error when a handler records a failure or fails the adapter's validation, or
// wrapping ErrCancelled when ctx ends first.
func generateFileGroup[A ArchitecturePort](
	ctx context.Context,
	group FileGroup[A],
	architecture A,
	target resolvedTarget,
	config generateConfig,
) ([]byte, error) {
	emitter := NewEmitter()
	if err := emitFilePreamble(emitter, group, target, config); err != nil {
		return nil, err
	}

	headerComment, err := groupHeaderComment(group, target.identifier)
	if err != nil {
		return nil, err
	}
	if headerComment != "" {
		emitter.Comment(headerComment)
	}

	var failures []error
	emitted := false
	for _, handler := range group.Handlers {
		if !targetsArchitecture(handler.Architectures, target.identifier) {
			continue
		}
		if emitted || headerComment != "" {
			emitter.Blank()
		}
		if err := guardHandler(ctx, emitter, handler, architecture, target.identifier); err != nil {
			if errors.Is(err, ErrCancelled) {
				return nil, err
			}
			failures = append(failures, fmt.Errorf("handler %s: %w", handler.Name, err))
		}
		emitted = true
	}

	if len(failures) > 0 {
		return nil, errors.Join(failures...)
	}
	return slices.Clone(emitter.Bytes()), nil
}

// emitFilePreamble writes the generated-code marker, optional file header, build
// constraint and include directives that open every generated .s file.
//
// Takes emitter (*Emitter) which receives the preamble.
// Takes group (FileGroup[A]) which supplies the constraint and includes.
// Takes target (resolvedTarget) which holds the resolved architecture metadata.
// Takes config (generateConfig) which supplies the marker tool name and file header.
//
// Returns error which wraps ErrInvalidOption when the composed build constraint does not
// parse.
func emitFilePreamble[A ArchitecturePort](
	emitter *Emitter,
	group FileGroup[A],
	target resolvedTarget,
	config generateConfig,
) error {
	constraintText := effectiveBuildConstraint(group, target.identifier)
	directive, err := composeBuildDirective(constraintText, target.buildConstraint)
	if err != nil {
		return err
	}

	emitter.Line("// Code generated by " + config.generatedByTool + "; DO NOT EDIT.")
	if config.fileHeader != "" {
		emitter.Blank()
		emitter.Raw(config.fileHeader + "\n")
	}
	emitter.Blank()
	emitter.Line(directive)
	emitter.Blank()

	if len(group.Includes) == 0 {
		return nil
	}
	for _, include := range group.Includes {
		emitter.Line("#include \"" + resolveArchInclude(include, target.identifier) + "\"")
	}
	emitter.Blank()
	return nil
}

// generateHandler emits one TEXT block and validates its body when the adapter supports
// validation.
//
// A separate emitter keeps handler resets from discarding earlier output.
//
// Takes fileEmitter (*Emitter) which receives the header before validation and the body
// on success.
// Takes handler (HandlerDefinition[A]) which defines the handler to emit.
// Takes architecture (A) which specifies the target architecture adapter.
// Takes identifier (Architecture) which is the resolved architecture identifier.
//
// Returns error which reports invalid comments, emission or validation failures, or
// cancellation wrapping ErrCancelled and the context's cause.
func generateHandler[A ArchitecturePort](
	ctx context.Context,
	fileEmitter *Emitter,
	handler HandlerDefinition[A],
	architecture A,
	identifier Architecture,
) error {
	if ctx.Err() != nil {
		return cancelledError(ctx)
	}
	comment := handler.Comment
	if handler.CommentFunction != nil {
		comment = handler.CommentFunction(identifier)
		if err := validateCommentText(comment); err != nil {
			return fmt.Errorf("comment function: %w", err)
		}
	}
	if comment != "" {
		fileEmitter.Comment(comment)
	}

	frameSize := handler.FrameSize
	if override, ok := handler.ArchFrameSize[identifier]; ok {
		frameSize = override
	}
	if frameSize == "" {
		frameSize = "$0"
	}

	flagsValue := handler.Flags
	if override, ok := handler.ArchFlags[identifier]; ok {
		flagsValue = override
	}
	flags := ", "
	if flagsValue != "" {
		flags = ", " + flagsValue + ", "
	}

	fileEmitter.Line("TEXT \xc2\xb7" + handler.Name + "(SB)" + flags + frameSize)

	handlerEmitter := NewEmitter()
	if err := emitHandlerBody(handlerEmitter, handler, architecture); err != nil {
		return err
	}
	if err := handlerEmitter.Err(); err != nil {
		return err
	}
	bodyText := handlerEmitter.String()
	fileEmitter.Raw(bodyText)

	validator, ok := any(architecture).(HandlerValidator)
	if !ok {
		return nil
	}
	return validateHandlerBody(ctx, validator, handler.Name, bodyText)
}

// validateHandlerBody checks the emitted body and recovers validator panics.
//
// Cancellation takes precedence over an error returned by the validator. A panic always
// reports a validation failure.
//
// Takes validator (HandlerValidator) which checks the body.
// Takes name (string) which is the handler name.
// Takes body (string) which is the emitted handler text.
//
// Returns error which wraps ErrHandlerValidation for failures and panics or ErrCancelled
// and the context's cause for cancellation.
func validateHandlerBody(ctx context.Context, validator HandlerValidator, name string, body string) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%w: validator panicked on handler %s: %v", ErrHandlerValidation, name, recovered)
		}
	}()
	err = validator.ValidateHandler(ctx, name, body)
	if ctx.Err() != nil {
		return cancelledError(ctx)
	}
	if err != nil && !errors.Is(err, ErrHandlerValidation) {
		return fmt.Errorf("%w: %w", ErrHandlerValidation, err)
	}
	return err
}

// targetsArchitecture reports whether an Architectures restriction admits the given
// architecture.
//
// Takes restriction ([]Architecture) which is a group's or handler's Architectures field.
// Takes architecture (Architecture) which is the architecture to match.
//
// Returns bool which is true when the architecture is admitted.
func targetsArchitecture(restriction []Architecture, architecture Architecture) bool {
	if restriction == nil {
		return true
	}
	return slices.Contains(restriction, architecture)
}

// assemblyPath returns the output path of a group's .s file for one architecture.
//
// Takes group (FileGroup[A]) which supplies the base name and output directory.
// Takes architecture (Architecture) which supplies the file name suffix.
//
// Returns string which is the joined output path.
func assemblyPath[A ArchitecturePort](group FileGroup[A], architecture Architecture) string {
	return filepath.Join(group.OutputDir, group.BaseName+"_"+string(architecture)+".s")
}

// resolveArchInclude rewrites a file name's architecture suffix for the target.
//
// Only a "_<architecture>" suffix directly before the extension is rewritten.
//
// Takes include (string) which is the include path.
// Takes architecture (Architecture) which is the target architecture.
//
// Returns string which is the include path for the target architecture.
func resolveArchInclude(include string, architecture Architecture) string {
	directory, file := path.Split(include)
	extension := path.Ext(file)
	stem := strings.TrimSuffix(file, extension)
	for _, known := range knownArchitectures {
		if trimmed, ok := strings.CutSuffix(stem, "_"+string(known)); ok {
			return directory + trimmed + "_" + string(architecture) + extension
		}
	}
	return include
}

// checkDuplicateRenderedPaths verifies that no two rendered files target the same cleaned
// output path.
//
// Takes files ([]RenderedFile) which are the candidate output files.
//
// Returns error which wraps ErrDuplicateOutput when a path repeats.
func checkDuplicateRenderedPaths(files []RenderedFile) error {
	outputs := make(outputRegistry, len(files))
	for index, file := range files {
		if err := outputs.claim(file.Path, fmt.Sprintf("rendered file %d", index)); err != nil {
			return err
		}
	}
	return nil
}

// compareWithExisting reads the file at filePath and compares it with the generated
// content.
//
// Takes reader (FileSystemReaderPort) which reads the existing file.
// Takes filePath (string) which is the file path to read and compare against.
// Takes generated ([]byte) which contains the newly generated content.
//
// Returns *Mismatch which describes the first difference found, or nil if the files match
// byte for byte.
// Returns error when the file exists but cannot be read.
func compareWithExisting(ctx context.Context, reader FileSystemReaderPort, filePath string, generated []byte) (*Mismatch, error) {
	existing, err := reader.ReadFile(ctx, filePath)
	if errors.Is(err, fs.ErrNotExist) {
		return &Mismatch{File: filePath, Line: 1, OnDisk: missingFileMarker, Generated: generatedContentMarker}, nil
	}
	if err != nil {
		return nil, err
	}
	if bytes.Equal(existing, generated) {
		return nil, nil
	}
	return firstDifference(filePath, existing, generated), nil
}

// firstDifference locates the first line at which two different files diverge.
//
// Takes filePath (string) which is the file path recorded in the mismatch.
// Takes existing ([]byte) which is the content on disk.
// Takes generated ([]byte) which is the generated content.
//
// Returns *Mismatch which describes the first difference.
func firstDifference(filePath string, existing []byte, generated []byte) *Mismatch {
	existingLines := strings.Split(string(existing), "\n")
	generatedLines := strings.Split(string(generated), "\n")
	shared := min(len(existingLines), len(generatedLines))
	for index := range shared {
		if existingLines[index] != generatedLines[index] {
			return &Mismatch{File: filePath, Line: index + 1, OnDisk: existingLines[index], Generated: generatedLines[index]}
		}
	}
	return &Mismatch{
		File:      filePath,
		Line:      shared + 1,
		OnDisk:    lineOrEndOfFile(existingLines, shared),
		Generated: lineOrEndOfFile(generatedLines, shared),
	}
}

// lineOrEndOfFile returns the line at index, or endOfFileMarker past the end.
//
// Takes lines ([]string) which are the split lines.
// Takes index (int) which is the zero-based line index.
//
// Returns string which is the line or the marker.
func lineOrEndOfFile(lines []string, index int) string {
	if index < len(lines) {
		return lines[index]
	}
	return endOfFileMarker
}

// groupHeaderComment resolves a group's header comment for one architecture, turning a
// panicking HeaderCommentFunction into an error.
//
// Takes group (FileGroup[A]) which supplies the comment or comment function.
// Takes architecture (Architecture) which is passed to the comment function.
//
// Returns comment (string) which is the header comment, possibly empty.
// Returns err (error) which wraps ErrHandlerEmission when the comment function panics, or
// ErrInvalidOption when its comment contains a //go: or //+build directive line.
func groupHeaderComment[A ArchitecturePort](group FileGroup[A], architecture Architecture) (comment string, err error) {
	if group.HeaderCommentFunction == nil {
		return group.HeaderComment, nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			comment, err = "", fmt.Errorf("%w: header comment function panicked: %v", ErrHandlerEmission, recovered)
		}
	}()
	comment = group.HeaderCommentFunction(architecture)
	if err := validateCommentText(comment); err != nil {
		return "", fmt.Errorf("header comment function: %w", err)
	}
	return comment, nil
}

// guardHandler emits one handler and converts emission panics to errors.
//
// Takes emitter (*Emitter) which receives the generated assembly.
// Takes handler (HandlerDefinition[A]) which defines the handler to emit.
// Takes architecture (A) which specifies the target architecture adapter.
// Takes identifier (Architecture) which is the resolved architecture identifier.
//
// Returns error which wraps ErrHandlerEmission when Emit or CommentFunction panics, or
// the error generateHandler returns.
func guardHandler[A ArchitecturePort](
	ctx context.Context,
	emitter *Emitter,
	handler HandlerDefinition[A],
	architecture A,
	identifier Architecture,
) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%w: handler %s panicked: %v", ErrHandlerEmission, handler.Name, recovered)
		}
	}()
	return generateHandler(ctx, emitter, handler, architecture, identifier)
}

// cancelledError reports that generation stopped because ctx ended.
//
// Returns error which wraps ErrCancelled and the cause of ctx.
func cancelledError(ctx context.Context) error {
	return fmt.Errorf("%w: %w", ErrCancelled, context.Cause(ctx))
}

// emitHandlerBody runs a handler's Emit function.
//
// Takes emitter (*Emitter) which receives the handler body.
// Takes handler (HandlerDefinition[A]) which supplies the Emit function.
// Takes architecture (A) which is passed to Emit.
//
// Returns error which wraps ErrMissingEmit when the handler has no Emit function.
func emitHandlerBody[A ArchitecturePort](emitter *Emitter, handler HandlerDefinition[A], architecture A) error {
	if handler.Emit == nil {
		return fmt.Errorf("%w: handler %s", ErrMissingEmit, handler.Name)
	}
	handler.Emit(emitter, architecture)
	return nil
}

// emitGeneratedFile runs the emit function of a header or Go file, turning a panic into
// an error.
//
// Takes emit (func([]ArchitecturePort) string) which is the plain Emit function, or nil.
// Takes emitWithError (func([]ArchitecturePort) (string, error)) which is the
// error-returning EmitWithError function, or nil.
// Takes architectures ([]ArchitecturePort) which are passed to the emit function.
//
// Returns []byte which is the file content.
// Returns error which wraps ErrFileEmission when the function fails or panics, or
// ErrMissingEmit when neither function is set.
func emitGeneratedFile(
	emit func(archs []ArchitecturePort) string,
	emitWithError func(archs []ArchitecturePort) (string, error),
	architectures []ArchitecturePort,
) (data []byte, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			data, err = nil, fmt.Errorf("%w: emit panicked: %v", ErrFileEmission, recovered)
		}
	}()
	switch {
	case emitWithError != nil:
		text, emitErr := emitWithError(architectures)
		if emitErr != nil {
			return nil, fmt.Errorf("%w: %w", ErrFileEmission, emitErr)
		}
		return []byte(text), nil
	case emit != nil:
		return []byte(emit(architectures)), nil
	}
	return nil, ErrMissingEmit
}

// composeBuildDirective combines a group's build constraint with its architecture suffix.
//
// An empty constraint yields the architecture alone. Both the group constraint and the
// architecture suffix are normalised and parenthesised when top-level OR expressions so
// operator precedence is preserved.
//
// Takes constraintText (string) which is the group's constraint, possibly empty.
// Takes architectureSuffix (string) which is the adapter's suffix, such as " && amd64" or
// "amd64".
//
// Returns string which is the complete directive line.
// Returns error which wraps ErrInvalidOption when either expression is empty/invalid or
// contains line breaks.
func composeBuildDirective(constraintText string, architectureSuffix string) (string, error) {
	if strings.ContainsAny(constraintText, lineBreakCharacters) ||
		strings.ContainsAny(architectureSuffix, lineBreakCharacters) {
		return "", fmt.Errorf("%w: build constraint must not contain line breaks", ErrInvalidOption)
	}
	suffixBody := strings.TrimSpace(architectureSuffix)
	suffixBody = strings.TrimSpace(strings.TrimPrefix(suffixBody, constraintConjunction))
	if suffixBody == "" {
		return "", fmt.Errorf("%w: architecture build constraint is empty", ErrInvalidOption)
	}
	parsedSuffix, err := parseBuildConstraint(suffixBody)
	if err != nil {
		return "", err
	}
	unwrappedSuffix := unwrapOuterParentheses(suffixBody, parsedSuffix)

	trimmedConstraint := strings.TrimSpace(constraintText)
	var expression string
	if trimmedConstraint == "" {
		expression = unwrappedSuffix
	} else {
		parsedConstraint, err := parseBuildConstraint(trimmedConstraint)
		if err != nil {
			return "", err
		}
		left := trimmedConstraint
		if _, isOr := parsedConstraint.(*constraint.OrExpr); isOr {
			left = "(" + left + ")"
		}
		right := unwrappedSuffix
		if _, isOr := parsedSuffix.(*constraint.OrExpr); isOr {
			right = "(" + right + ")"
		}
		expression = left + " " + constraintConjunction + " " + right
	}
	directive := buildDirectivePrefix + expression
	if _, err := constraint.Parse(directive); err != nil {
		return "", fmt.Errorf("%w: build constraint %q: %w", ErrInvalidOption, directive, err)
	}
	return directive, nil
}

// unwrapOuterParentheses removes redundant outer parentheses from a build expression when
// doing so preserves the parsed expression.
//
// Takes expression (string) which is the raw build expression.
// Takes parsed (constraint.Expr) which is the already-parsed form of expression.
//
// Returns string which is expression without redundant outer parentheses.
func unwrapOuterParentheses(expression string, parsed constraint.Expr) string {
	trimmed := strings.TrimSpace(expression)
	for strings.HasPrefix(trimmed, "(") && strings.HasSuffix(trimmed, ")") {
		inner := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
		reparsed, err := parseBuildConstraint(inner)
		if err != nil || reparsed.String() != parsed.String() {
			break
		}
		trimmed = inner
	}
	return trimmed
}

// parseBuildConstraint parses a build constraint expression written without the
// //go:build prefix.
//
// Takes constraintText (string) which is the expression.
//
// Returns constraint.Expr which is the parsed expression.
// Returns error which wraps ErrInvalidOption when the expression does not parse or
// contains line breaks.
func parseBuildConstraint(constraintText string) (constraint.Expr, error) {
	if strings.ContainsAny(constraintText, lineBreakCharacters) {
		return nil, fmt.Errorf("%w: build constraint %q must be single-line", ErrInvalidOption, constraintText)
	}
	parsed, err := constraint.Parse(buildDirectivePrefix + constraintText)
	if err != nil {
		return nil, fmt.Errorf("%w: build constraint %q: %w", ErrInvalidOption, constraintText, err)
	}
	return parsed, nil
}
