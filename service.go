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

// generatedFile is one fully generated output file waiting to be written or compared.
type generatedFile struct {
	// path is the output path relative to the project root.
	path string

	// data is the complete file content.
	data []byte
}

// GenerateFiles generates all .s, .h and (optionally) .go files for the given file groups
// and target architectures, then writes them via the provided writer.
//
// Every file is generated before any is written, so a failing handler leaves the files on
// disk untouched.
//
// Takes writer (FileSystemWriterPort) which writes the generated files.
// Takes architectures ([]A) which lists the target architectures.
// Takes groups ([]FileGroup[A]) which defines the handler file groups.
// Takes headers ([]HeaderFile) which defines the header files to generate.
// Takes goFiles ([]GoFile) which defines the Go source files to generate alongside the
// .s/.h outputs. Pass nil to skip Go-file generation.
// Takes options (...Option) which configure the generated-file header. Pass the same
// options to GenerateAndValidate so validation compares against byte-identical output.
//
// Returns error when the inputs are invalid, generation fails or a file write fails.
func GenerateFiles[A ArchitecturePort](
	writer FileSystemWriterPort,
	architectures []A,
	groups []FileGroup[A],
	headers []HeaderFile,
	goFiles []GoFile,
	options ...Option,
) error {
	if writer == nil {
		return fmt.Errorf("%w: writer is nil", ErrInvalidOption)
	}
	files, err := prepareFiles(architectures, groups, headers, goFiles, options)
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := writer.WriteFile(file.path, file.data); err != nil {
			return fmt.Errorf("writing %s: %w", file.path, err)
		}
	}
	return nil
}

// GenerateAndValidate generates all files into memory and compares each against the
// existing file read through reader.
//
// Takes reader (FileSystemReaderPort) which reads the existing files.
// Takes architectures ([]A) which lists the target architectures.
// Takes groups ([]FileGroup[A]) which defines the handler file groups.
// Takes headers ([]HeaderFile) which defines the header files to validate.
// Takes goFiles ([]GoFile) which defines the generated Go source files to validate. Pass
// nil to skip Go-file validation.
// Takes options (...Option) which configure the generated-file header. Pass the same
// options used with GenerateFiles so validation compares against byte-identical output.
//
// Returns []Mismatch which lists the first difference in every differing file.
// Returns error when the inputs are invalid, generation fails or a file cannot be read.
func GenerateAndValidate[A ArchitecturePort](
	reader FileSystemReaderPort,
	architectures []A,
	groups []FileGroup[A],
	headers []HeaderFile,
	goFiles []GoFile,
	options ...Option,
) ([]Mismatch, error) {
	if reader == nil {
		return nil, fmt.Errorf("%w: reader is nil", ErrInvalidOption)
	}
	files, err := prepareFiles(architectures, groups, headers, goFiles, options)
	if err != nil {
		return nil, err
	}
	var mismatches []Mismatch
	for _, file := range files {
		mismatch, err := compareWithExisting(reader, file.path, file.data)
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", file.path, err)
		}
		if mismatch != nil {
			mismatches = append(mismatches, *mismatch)
		}
	}
	return mismatches, nil
}

// prepareFiles validates the generation inputs and generates every output file.
//
// Takes architectures ([]A) which lists the target architectures.
// Takes groups ([]FileGroup[A]) which defines the handler file groups.
// Takes headers ([]HeaderFile) which defines the header files.
// Takes goFiles ([]GoFile) which defines the Go source files.
// Takes options ([]Option) which configure the generated-file header.
//
// Returns []generatedFile which holds every output in generation order.
// Returns error when the inputs are invalid or any file fails to generate.
func prepareFiles[A ArchitecturePort](
	architectures []A,
	groups []FileGroup[A],
	headers []HeaderFile,
	goFiles []GoFile,
	options []Option,
) ([]generatedFile, error) {
	if err := validateGeneration(architectures, groups, headers, goFiles); err != nil {
		return nil, err
	}
	config := newGenerateConfig(options)
	files, err := generateAssemblyFiles(architectures, groups, config)
	if err != nil {
		return nil, err
	}
	architecturePorts := toArchitecturePorts(architectures)
	var failures []error
	for _, header := range headers {
		outputPath := filepath.Join(header.Dir, header.Name)
		data, err := emitGeneratedFile(header.Emit, header.EmitWithError, architecturePorts)
		if err != nil {
			failures = append(failures, fmt.Errorf("generating header %s: %w", outputPath, err))
			continue
		}
		files = append(files, generatedFile{path: outputPath, data: data})
	}
	for _, goFile := range goFiles {
		outputPath := filepath.Join(goFile.Dir, goFile.Name)
		data, err := emitGeneratedFile(goFile.Emit, goFile.EmitWithError, architecturePorts)
		if err != nil {
			failures = append(failures, fmt.Errorf("generating Go file %s: %w", outputPath, err))
			continue
		}
		files = append(files, generatedFile{path: outputPath, data: data})
	}
	if len(failures) > 0 {
		return nil, errors.Join(failures...)
	}
	return files, nil
}

// generateAssemblyFiles generates the .s file of every group for every architecture the
// group targets, reporting every failing file rather than only the first.
//
// Takes architectures ([]A) which lists the target architectures.
// Takes groups ([]FileGroup[A]) which defines the handler file groups.
// Takes config (generateConfig) which is the resolved header configuration.
//
// Returns []generatedFile which holds the generated assembly files.
// Returns error which joins the failure of every file that could not be generated.
func generateAssemblyFiles[A ArchitecturePort](
	architectures []A,
	groups []FileGroup[A],
	config generateConfig,
) ([]generatedFile, error) {
	var files []generatedFile
	var failures []error
	for _, group := range groups {
		for _, architecture := range architectures {
			if !targetsArchitecture(group.Architectures, architecture.Arch()) {
				continue
			}
			outputPath := assemblyPath(group, architecture.Arch())
			data, err := generateFileGroup(group, architecture, config)
			if err != nil {
				failures = append(failures, fmt.Errorf("generating %s: %w", outputPath, err))
				continue
			}
			files = append(files, generatedFile{path: outputPath, data: data})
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
// Takes architecture (A) which specifies the target architecture.
// Takes config (generateConfig) which supplies the generated-code marker and optional
// header.
//
// Returns []byte which contains the assembled file content.
// Returns error when a handler records a failure or fails the adapter's validation.
func generateFileGroup[A ArchitecturePort](group FileGroup[A], architecture A, config generateConfig) ([]byte, error) {
	emitter := NewEmitter()
	if err := emitFilePreamble(emitter, group, architecture, config); err != nil {
		return nil, err
	}

	headerComment, err := groupHeaderComment(group, architecture.Arch())
	if err != nil {
		return nil, err
	}
	if headerComment != "" {
		emitter.Comment(headerComment)
	}

	var failures []error
	emitted := false
	for _, handler := range group.Handlers {
		if !targetsArchitecture(handler.Architectures, architecture.Arch()) {
			continue
		}
		if emitted || headerComment != "" {
			emitter.Blank()
		}
		if err := guardHandler(emitter, handler, architecture); err != nil {
			failures = append(failures, fmt.Errorf("handler %s: %w", handler.Name, err))
		}
		emitted = true
	}

	if len(failures) > 0 {
		return nil, errors.Join(failures...)
	}
	return emitter.Bytes(), nil
}

// emitFilePreamble writes the generated-code marker, optional file header, build
// constraint and include directives that open every generated .s file.
//
// Takes emitter (*Emitter) which receives the preamble.
// Takes group (FileGroup[A]) which supplies the constraint and includes.
// Takes architecture (A) which specifies the target architecture.
// Takes config (generateConfig) which supplies the marker tool name and file header.
//
// Returns error which wraps ErrInvalidOption when the composed build constraint does not
// parse.
func emitFilePreamble[A ArchitecturePort](emitter *Emitter, group FileGroup[A], architecture A, config generateConfig) error {
	constraintText := group.BuildConstraint
	if override, ok := group.ArchBuildConstraint[architecture.Arch()]; ok {
		constraintText = override
	}
	directive, err := composeBuildDirective(constraintText, architecture.BuildConstraint())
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
		emitter.Line("#include \"" + resolveArchInclude(include, architecture.Arch()) + "\"")
	}
	emitter.Blank()
	return nil
}

// generateHandler emits a single TEXT block for the given handler definition.
//
// Takes emitter (*Emitter) which receives the generated assembly.
// Takes handler (HandlerDefinition[A]) which defines the handler to emit.
// Takes architecture (A) which specifies the target architecture.
//
// Returns error when the handler records a failure on the emitter, when its Emit or
// CommentFunction panics or, for an adapter that implements HandlerValidator, when its
// body fails validation.
func generateHandler[A ArchitecturePort](emitter *Emitter, handler HandlerDefinition[A], architecture A) error {
	comment := handler.Comment
	if handler.CommentFunction != nil {
		comment = handler.CommentFunction(architecture.Arch())
	}
	if comment != "" {
		emitter.Comment(comment)
	}

	frameSize := handler.FrameSize
	if override, ok := handler.ArchFrameSize[architecture.Arch()]; ok {
		frameSize = override
	}
	if frameSize == "" {
		frameSize = "$0"
	}

	flagsValue := handler.Flags
	if override, ok := handler.ArchFlags[architecture.Arch()]; ok {
		flagsValue = override
	}
	flags := ", "
	if flagsValue != "" {
		flags = ", " + flagsValue + ", "
	}

	emitter.Line("TEXT \xc2\xb7" + handler.Name + "(SB)" + flags + frameSize)

	bodyStart := emitter.Len()
	failuresBefore := len(emitter.failures)
	if err := emitHandlerBody(emitter, handler, architecture); err != nil {
		return err
	}
	if len(emitter.failures) > failuresBefore {
		return errors.Join(emitter.failures[failuresBefore:]...)
	}
	validator, ok := any(architecture).(HandlerValidator)
	if !ok {
		return nil
	}
	err := validator.ValidateHandler(handler.Name, string(emitter.Bytes()[bodyStart:]))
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
func compareWithExisting(reader FileSystemReaderPort, filePath string, generated []byte) (*Mismatch, error) {
	existing, err := reader.ReadFile(filePath)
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
// Returns string which is the header comment, possibly empty.
// Returns error which wraps ErrHandlerEmission when the comment function panics.
func groupHeaderComment[A ArchitecturePort](group FileGroup[A], architecture Architecture) (comment string, err error) {
	if group.HeaderCommentFunction == nil {
		return group.HeaderComment, nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			comment, err = "", fmt.Errorf("%w: header comment function panicked: %v", ErrHandlerEmission, recovered)
		}
	}()
	return group.HeaderCommentFunction(architecture), nil
}

// guardHandler runs generateHandler and turns a panic raised while emitting the handler
// into an error, so one broken handler cannot crash the generator.
//
// Takes emitter (*Emitter) which receives the generated assembly.
// Takes handler (HandlerDefinition[A]) which defines the handler to emit.
// Takes architecture (A) which specifies the target architecture.
//
// Returns error which wraps ErrHandlerEmission when the handler panics, or the error
// generateHandler returns.
func guardHandler[A ArchitecturePort](emitter *Emitter, handler HandlerDefinition[A], architecture A) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%w: handler %s panicked: %v", ErrHandlerEmission, handler.Name, recovered)
		}
	}()
	return generateHandler(emitter, handler, architecture)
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
// An empty constraint yields the architecture alone. An OR expression is parenthesised so
// the architecture applies to every alternative.
//
// Takes constraintText (string) which is the group's constraint, possibly empty.
// Takes architectureSuffix (string) which is the adapter's suffix, such as " && amd64".
//
// Returns string which is the complete directive line.
// Returns error which wraps ErrInvalidOption when the constraint or the composed line
// does not parse.
func composeBuildDirective(constraintText string, architectureSuffix string) (string, error) {
	var expression string
	if strings.TrimSpace(constraintText) == "" {
		trimmedSuffix := strings.TrimSpace(architectureSuffix)
		expression = strings.TrimSpace(strings.TrimPrefix(trimmedSuffix, constraintConjunction))
	} else {
		parsed, err := parseBuildConstraint(constraintText)
		if err != nil {
			return "", err
		}
		if _, isOr := parsed.(*constraint.OrExpr); isOr {
			constraintText = "(" + constraintText + ")"
		}
		expression = constraintText + architectureSuffix
	}
	directive := buildDirectivePrefix + expression
	if _, err := constraint.Parse(directive); err != nil {
		return "", fmt.Errorf("%w: build constraint %q: %w", ErrInvalidOption, directive, err)
	}
	return directive, nil
}

// parseBuildConstraint parses a build constraint expression written without the
// //go:build prefix.
//
// Takes constraintText (string) which is the expression.
//
// Returns constraint.Expr which is the parsed expression.
// Returns error which wraps ErrInvalidOption when the expression does not parse.
func parseBuildConstraint(constraintText string) (constraint.Expr, error) {
	parsed, err := constraint.Parse(buildDirectivePrefix + constraintText)
	if err != nil {
		return nil, fmt.Errorf("%w: build constraint %q: %w", ErrInvalidOption, constraintText, err)
	}
	return parsed, nil
}
