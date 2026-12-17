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
	"errors"
	"fmt"
	"go/build/constraint"
	"go/token"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

const (
	// pathSeparators lists the characters a file or symbol name may not contain.
	pathSeparators = `/\`

	// fileLocalSuffix marks a DATA symbol as private to its assembly file.
	fileLocalSuffix = "<>"

	// middleDot separates a package path from a name in a Go assembler symbol.
	middleDot = '\u00b7'

	// goDirectivePrefix opens a //go: directive line, such as //go:build.
	goDirectivePrefix = "//go:"

	// legacyBuildDirectivePrefix opens a legacy // +build constraint line.
	legacyBuildDirectivePrefix = "//+build"

	// forbiddenIncludeCharacters lists characters that break a #include "..." directive.
	forbiddenIncludeCharacters = "\"\r\n"
)

var (
	// errNilArchitecture reports an adapter that is nil or cannot report its identity.
	errNilArchitecture = errors.New("adapter is nil or unusable")

	// exclusiveOperatingSystems lists GOOS build tags no two of which hold in one build.
	// Tags implied by another, such as android (linux), illumos (solaris) and ios (darwin),
	// are left out.
	exclusiveOperatingSystems = map[string]struct{}{
		"aix": {}, "darwin": {}, "dragonfly": {}, "freebsd": {}, "hurd": {}, "js": {},
		"linux": {}, "netbsd": {}, "openbsd": {}, "plan9": {}, "solaris": {},
		"wasip1": {}, "windows": {}, "zos": {},
	}
)

// resolvedTarget holds one validated architecture adapter's identifier and build suffix.
type resolvedTarget struct {
	// identifier is the resolved Architecture value.
	identifier Architecture

	// buildConstraint is the resolved BuildConstraint suffix.
	buildConstraint string
}

// symbolKey identifies one TEXT symbol emitted in a Go package directory for a concrete
// architecture, before build constraints are considered.
type symbolKey struct {
	// directory is the cleaned output directory.
	directory string

	// architecture is the concrete architecture (ppc64x expands to ppc64 and ppc64le).
	architecture Architecture

	// name is the handler symbol name.
	name string
}

// symbolClaim records one group's claim on a symbol under its build constraint.
type symbolClaim struct {
	// buildConstraint is the parsed effective group build constraint, or nil when the group
	// has none.
	buildConstraint constraint.Expr

	// owner describes the claiming group for error messages.
	owner string
}

// outputRegistry records every output path and the definition that claimed it.
type outputRegistry map[string]string

// symbolRegistry records every emitted TEXT symbol and the claims made on it.
type symbolRegistry map[symbolKey][]symbolClaim

// claim registers an output path for owner.
//
// Takes outputPath (string) which is the path being claimed.
// Takes owner (string) which describes the claimant for the error message.
//
// Returns error which wraps ErrDuplicateOutput when the path is already claimed.
func (r outputRegistry) claim(outputPath string, owner string) error {
	cleaned := filepath.Clean(outputPath)
	if previous, ok := r[cleaned]; ok {
		return fmt.Errorf("%w: %s is produced by both %s and %s", ErrDuplicateOutput, cleaned, previous, owner)
	}
	r[cleaned] = owner
	return nil
}

// claim registers a handler symbol for every concrete architecture covered by target.
//
// Two claims on one symbol clash unless their build constraints can never hold together,
// which is recognised when one constraint is the negation of the other or both name
// different mutually exclusive operating systems.
//
// Takes directory (string) which is the cleaned output directory.
// Takes target (Architecture) which is the active target architecture.
// Takes buildConstraint (constraint.Expr) which is the group's parsed effective build
// constraint, or nil when the group has none.
// Takes name (string) which is the handler symbol name.
// Takes owner (string) which describes the claiming group.
//
// Returns error which wraps ErrDuplicateHandler when an overlapping claim exists.
func (s symbolRegistry) claim(
	directory string,
	target Architecture,
	buildConstraint constraint.Expr,
	name string,
	owner string,
) error {
	for _, concrete := range expandConcreteArchitectures(target) {
		key := symbolKey{directory: directory, architecture: concrete, name: name}
		for _, previous := range s[key] {
			if !constraintsAreDisjoint(previous.buildConstraint, buildConstraint) {
				return fmt.Errorf("%w: %q on %s in %q is produced by both %s and %s",
					ErrDuplicateHandler, name, concrete, directory, previous.owner, owner)
			}
		}
		s[key] = append(s[key], symbolClaim{buildConstraint: buildConstraint, owner: owner})
	}
	return nil
}

// validateAndResolveGeneration validates all generation inputs and returns the resolved
// target metadata so adapters are queried only once.
//
// Takes architectures ([]A) which lists the target architectures.
// Takes groups ([]FileGroup[A]) which defines the handler file groups.
// Takes headers ([]HeaderFile) which defines the header files.
// Takes goFiles ([]GoFile) which defines the Go source files.
//
// Returns []resolvedTarget which holds each adapter's resolved identifier and build
// suffix.
// Returns error which joins every problem found, or nil when the inputs are valid.
func validateAndResolveGeneration[A ArchitecturePort](
	architectures []A,
	groups []FileGroup[A],
	headers []HeaderFile,
	goFiles []GoFile,
) ([]resolvedTarget, error) {
	targets, problems := validateTargetArchitectures(architectures)
	outputs := make(outputRegistry)
	symbols := make(symbolRegistry)
	for index, group := range groups {
		problems = append(problems, validateGroup(index, group, targets, outputs, symbols)...)
	}
	for _, header := range headers {
		emitters := countEmitters(header.Emit != nil, header.EmitWithError != nil)
		problems = append(problems, validateGeneratedFile("header", header.Dir, header.Name, emitters, outputs)...)
	}
	for _, goFile := range goFiles {
		emitters := countEmitters(goFile.Emit != nil, goFile.EmitWithError != nil)
		problems = append(problems, validateGeneratedFile("Go file", goFile.Dir, goFile.Name, emitters, outputs)...)
	}
	return targets, errors.Join(problems...)
}

// validateTargetArchitectures checks that at least one architecture is given and that
// every one is known, unique and returns a valid build constraint suffix.
//
// Takes architectures ([]A) which lists the target architectures.
//
// Returns []resolvedTarget which holds the valid resolved adapters in order.
// Returns []error which lists the problems found.
func validateTargetArchitectures[A ArchitecturePort](architectures []A) ([]resolvedTarget, []error) {
	if len(architectures) == 0 {
		return nil, []error{fmt.Errorf("%w: no target architectures", ErrEmptyArchitectures)}
	}
	var problems []error
	targets := make([]resolvedTarget, 0, len(architectures))
	seen := make([]Architecture, 0, len(architectures))
	for index, architecture := range architectures {
		resolved, err := resolveArchitectureAdapter(architecture)
		if err != nil {
			problems = append(problems, fmt.Errorf("%w: architecture %d: %w", ErrUnknownArchitecture, index, err))
			continue
		}
		if !slices.Contains(knownArchitectures, resolved.identifier) || slices.Contains(seen, resolved.identifier) {
			problems = append(problems, fmt.Errorf("%w: %q", ErrUnknownArchitecture, resolved.identifier))
			continue
		}
		if _, err := composeBuildDirective("", resolved.buildConstraint); err != nil {
			problems = append(problems, fmt.Errorf("architecture %s: %w", resolved.identifier, err))
		}
		seen = append(seen, resolved.identifier)
		targets = append(targets, resolved)
	}
	return targets, problems
}

// resolveArchitectureAdapter queries an adapter's Arch and BuildConstraint once under
// panic recovery so a nil or panicking adapter produces an error instead of crashing.
//
// Takes architecture (A) which is the adapter to query.
//
// Returns resolved (resolvedTarget) which holds the adapter's identifier and build
// suffix.
// Returns err (error) when the adapter is nil or either method panics.
func resolveArchitectureAdapter[A ArchitecturePort](architecture A) (resolved resolvedTarget, err error) {
	if any(architecture) == nil {
		return resolvedTarget{}, errNilArchitecture
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			resolved = resolvedTarget{identifier: "", buildConstraint: ""}
			err = fmt.Errorf("%w: adapter panicked: %v", errNilArchitecture, recovered)
		}
	}()
	return resolvedTarget{
		identifier:      architecture.Arch(),
		buildConstraint: architecture.BuildConstraint(),
	}, nil
}

// validateGroup checks one file group, its handlers, its output paths and its emitted
// symbols.
//
// Takes index (int) which is the group's position, used when its name is invalid.
// Takes group (FileGroup[A]) which is the group to check.
// Takes targets ([]resolvedTarget) which lists the valid target architectures.
// Takes outputs (outputRegistry) which records the output paths claimed so far.
// Takes symbols (symbolRegistry) which records the handler symbols claimed so far.
//
// Returns []error which lists the problems found.
func validateGroup[A ArchitecturePort](
	index int,
	group FileGroup[A],
	targets []resolvedTarget,
	outputs outputRegistry,
	symbols symbolRegistry,
) []error {
	owner := fmt.Sprintf("group %q", group.BaseName)
	if group.BaseName == "" {
		owner = fmt.Sprintf("group %d", index)
	}
	var problems []error
	baseNameErr := validateName(group.BaseName)
	if baseNameErr != nil {
		problems = append(problems, fmt.Errorf("%s: base name: %w", owner, baseNameErr))
	}
	outputDirectoryErr := validateDirectory(group.OutputDir)
	if outputDirectoryErr != nil {
		problems = append(problems, fmt.Errorf("%s: output directory: %w", owner, outputDirectoryErr))
	}
	problems = append(problems, validateIncludes(owner, group.Includes)...)
	if err := validateCommentText(group.HeaderComment); err != nil {
		problems = append(problems, fmt.Errorf("%s: header comment: %w", owner, err))
	}
	problems = append(problems, validateRestriction(owner, group.Architectures)...)
	problems = append(problems, validateOverrideKeys(owner+" ArchBuildConstraint", group.ArchBuildConstraint)...)
	problems = append(problems, validateConstraints(owner, group.BuildConstraint, group.ArchBuildConstraint)...)
	for _, handler := range group.Handlers {
		problems = append(problems, validateHandler(owner, handler)...)
	}
	problems = append(problems, validateGroupTargets(owner, group, targets, outputs, symbols, baseNameErr == nil && outputDirectoryErr == nil)...)
	return problems
}

// validateGroupTargets checks build directives, symbol uniqueness, output path claims and
// overlapping architecture targets for one file group.
//
// Takes owner (string) which labels the group in errors.
// Takes group (FileGroup[A]) which is the group being checked.
// Takes targets ([]resolvedTarget) which lists the valid target architectures.
// Takes outputs (outputRegistry) which records the output paths claimed so far.
// Takes symbols (symbolRegistry) which records the handler symbols claimed so far.
// Takes canClaimPaths (bool) which reports whether the group's base name and directory
// passed validation.
//
// Returns []error which lists the problems found across the group's targets.
func validateGroupTargets[A ArchitecturePort](
	owner string,
	group FileGroup[A],
	targets []resolvedTarget,
	outputs outputRegistry,
	symbols symbolRegistry,
	canClaimPaths bool,
) []error {
	cleanDirectory := cleanOutputDirectory(group.OutputDir)
	var problems []error
	var activeTargets []Architecture
	for _, target := range targets {
		if !targetsArchitecture(group.Architectures, target.identifier) {
			continue
		}
		activeTargets = append(activeTargets, target.identifier)
		effectiveConstraint := effectiveBuildConstraint(group, target.identifier)
		if _, err := composeBuildDirective(effectiveConstraint, target.buildConstraint); err != nil {
			problems = append(problems, fmt.Errorf("%s (%s): %w", owner, target.identifier, err))
		}
		if parsedConstraint, err := parseOptionalBuildConstraint(effectiveConstraint); err == nil {
			problems = append(problems, claimGroupSymbols(owner, cleanDirectory, target.identifier, parsedConstraint, group.Handlers, symbols)...)
		}
		if !canClaimPaths {
			continue
		}
		if err := outputs.claim(assemblyPath(group, target.identifier), owner); err != nil {
			problems = append(problems, err)
		}
	}
	if group.Architectures == nil {
		problems = append(problems, validateOverlappingArchitectures(owner, activeTargets)...)
	}
	return problems
}

// validateIncludes checks that every #include path is non-empty and cannot break out of
// its quoted #include directive.
//
// Takes owner (string) which describes the enclosing group for error messages.
// Takes includes ([]string) which are the configured include paths.
//
// Returns []error which lists one problem per invalid include.
func validateIncludes(owner string, includes []string) []error {
	var problems []error
	for _, include := range includes {
		if strings.TrimSpace(include) == "" || strings.ContainsAny(include, forbiddenIncludeCharacters) {
			problems = append(problems, fmt.Errorf("%s: include %q: %w", owner, include, ErrInvalidPath))
		}
	}
	return problems
}

// validateHandler checks one handler definition.
//
// Takes owner (string) which describes the enclosing group for error messages.
// Takes handler (HandlerDefinition[A]) which is the handler to check.
//
// Returns []error which lists the problems found.
func validateHandler[A ArchitecturePort](owner string, handler HandlerDefinition[A]) []error {
	handlerOwner := fmt.Sprintf("%s handler %q", owner, handler.Name)
	var problems []error
	if !isHandlerSymbol(handler.Name) {
		problems = append(problems, fmt.Errorf("%s: %w: handler name must be a Go identifier, optionally with a <> suffix", handlerOwner, ErrInvalidName))
	}
	if err := validateCommentText(handler.Comment); err != nil {
		problems = append(problems, fmt.Errorf("%s: comment: %w", handlerOwner, err))
	}
	if handler.Emit == nil {
		problems = append(problems, fmt.Errorf("%s: %w", handlerOwner, ErrMissingEmit))
	}
	if strings.ContainsAny(handler.Flags, lineBreakCharacters) {
		problems = append(problems, fmt.Errorf("%s: %w: Flags must be single-line", handlerOwner, ErrInvalidOption))
	}
	if strings.ContainsAny(handler.FrameSize, lineBreakCharacters) {
		problems = append(problems, fmt.Errorf("%s: %w: FrameSize must be single-line", handlerOwner, ErrInvalidOption))
	}
	problems = append(problems, validateRestriction(handlerOwner, handler.Architectures)...)
	problems = append(problems, validateOverrideKeys(handlerOwner+" ArchFlags", handler.ArchFlags)...)
	problems = append(problems, validateOverrideKeys(handlerOwner+" ArchFrameSize", handler.ArchFrameSize)...)
	problems = append(problems, validateSingleLineOverrides(handlerOwner+" ArchFlags", handler.ArchFlags)...)
	problems = append(problems, validateSingleLineOverrides(handlerOwner+" ArchFrameSize", handler.ArchFrameSize)...)
	return problems
}

// validateSingleLineOverrides checks that no per-architecture override contains newlines.
//
// Takes owner (string) which describes the override map for error messages.
// Takes overrides (map[Architecture]string) which are the override values.
//
// Returns []error which lists one problem per multi-line override value.
func validateSingleLineOverrides(owner string, overrides map[Architecture]string) []error {
	var problems []error
	for _, architecture := range slices.Sorted(maps.Keys(overrides)) {
		if strings.ContainsAny(overrides[architecture], lineBreakCharacters) {
			problems = append(problems, fmt.Errorf("%s[%s]: %w: value must be single-line",
				owner, architecture, ErrInvalidOption))
		}
	}
	return problems
}

// claimGroupSymbols records each handler emitted for one target in symbols, detecting
// both within-group duplicates and cross-group symbol collisions in the same directory.
//
// Takes owner (string) which describes the enclosing group.
// Takes directory (string) which is the cleaned output directory.
// Takes target (Architecture) which is the active target architecture.
// Takes buildConstraint (constraint.Expr) which is the parsed effective group build
// constraint, or nil when the group has none.
// Takes handlers ([]HandlerDefinition[A]) which are the group's handlers.
// Takes symbols (symbolRegistry) which tracks all claimed symbols.
//
// Returns []error which lists every duplicate symbol found.
func claimGroupSymbols[A ArchitecturePort](
	owner string,
	directory string,
	target Architecture,
	buildConstraint constraint.Expr,
	handlers []HandlerDefinition[A],
	symbols symbolRegistry,
) []error {
	seenInGroup := make(map[string]struct{}, len(handlers))
	var problems []error
	for _, handler := range handlers {
		if !targetsArchitecture(handler.Architectures, target) {
			continue
		}
		if _, duplicate := seenInGroup[handler.Name]; duplicate {
			problems = append(problems, fmt.Errorf("%s: %w: %q on %s", owner, ErrDuplicateHandler, handler.Name, target))
			continue
		}
		seenInGroup[handler.Name] = struct{}{}
		if !isHandlerSymbol(handler.Name) {
			continue
		}
		if err := symbols.claim(directory, target, buildConstraint, handler.Name, owner); err != nil {
			problems = append(problems, err)
		}
	}
	return problems
}

// validateRestriction checks that an architecture restriction is valid and free of
// duplicates or overlapping ppc64x pairs.
//
// Takes owner (string) which describes the restricted definition for error messages.
// Takes restriction ([]Architecture) which is the Architectures field.
//
// Returns []error which lists the problems found.
func validateRestriction(owner string, restriction []Architecture) []error {
	if restriction == nil {
		return nil
	}
	if len(restriction) == 0 {
		return []error{fmt.Errorf("%s: %w: use nil to target every architecture", owner, ErrEmptyArchitectures)}
	}
	var problems []error
	seen := make([]Architecture, 0, len(restriction))
	for _, architecture := range restriction {
		if !slices.Contains(knownArchitectures, architecture) || slices.Contains(seen, architecture) {
			problems = append(problems, fmt.Errorf("%s: %w: %q", owner, ErrUnknownArchitecture, architecture))
			continue
		}
		seen = append(seen, architecture)
	}
	problems = append(problems, validateOverlappingArchitectures(owner, seen)...)
	return problems
}

// validateOverlappingArchitectures rejects lists that combine ArchitecturePPC64X with
// ArchitecturePPC64 or ArchitecturePPC64LE, which would build conflicting files on the
// same target.
//
// Takes owner (string) which describes the group or restriction for error messages.
// Takes architectures ([]Architecture) which are the active architectures to check.
//
// Returns []error which lists one problem per overlapping architecture pair.
func validateOverlappingArchitectures(owner string, architectures []Architecture) []error {
	if !slices.Contains(architectures, ArchitecturePPC64X) {
		return nil
	}
	var problems []error
	for _, conflicting := range []Architecture{ArchitecturePPC64, ArchitecturePPC64LE} {
		if slices.Contains(architectures, conflicting) {
			problems = append(problems, fmt.Errorf("%s: %w: %s overlaps with %s",
				owner, ErrOverlappingArchitecture, ArchitecturePPC64X, conflicting))
		}
	}
	return problems
}

// validateOverrideKeys checks that every key of a per-architecture override map is a
// known architecture.
//
// Takes owner (string) which describes the override for error messages.
// Takes overrides (map[Architecture]string) which is the override map.
//
// Returns []error which lists one problem per unknown key, in sorted order.
func validateOverrideKeys(owner string, overrides map[Architecture]string) []error {
	var problems []error
	for _, architecture := range slices.Sorted(maps.Keys(overrides)) {
		if !slices.Contains(knownArchitectures, architecture) {
			problems = append(problems, fmt.Errorf("%s: %w: %q", owner, ErrUnknownArchitecture, architecture))
		}
	}
	return problems
}

// validateConstraints checks that a group's build constraint and every per-architecture
// override parse as build constraint expressions.
//
// Takes owner (string) which describes the group for error messages.
// Takes constraintText (string) which is the group's BuildConstraint.
// Takes overrides (map[Architecture]string) which is the group's ArchBuildConstraint.
//
// Returns []error which lists one problem per constraint that does not parse, with the
// overrides in sorted order.
func validateConstraints(owner string, constraintText string, overrides map[Architecture]string) []error {
	var problems []error
	if err := validateConstraint(constraintText); err != nil {
		problems = append(problems, fmt.Errorf("%s: %w", owner, err))
	}
	for _, architecture := range slices.Sorted(maps.Keys(overrides)) {
		if err := validateConstraint(overrides[architecture]); err != nil {
			problems = append(problems, fmt.Errorf("%s ArchBuildConstraint[%s]: %w", owner, architecture, err))
		}
	}
	return problems
}

// validateGeneratedFile checks a header or Go file definition and claims its output path.
//
// Takes kind (string) which names the definition kind for error messages.
// Takes directory (string) which is the output directory.
// Takes name (string) which is the output file name.
// Takes emitters (int) which is how many of Emit and EmitWithError are set.
// Takes outputs (outputRegistry) which records the output paths claimed so far.
//
// Returns []error which lists the problems found.
func validateGeneratedFile(kind string, directory string, name string, emitters int, outputs outputRegistry) []error {
	owner := fmt.Sprintf("%s %q", kind, name)
	var problems []error
	nameErr := validateName(name)
	if nameErr != nil {
		problems = append(problems, fmt.Errorf("%s: name: %w", owner, nameErr))
	}
	directoryErr := validateDirectory(directory)
	if directoryErr != nil {
		problems = append(problems, fmt.Errorf("%s: directory: %w", owner, directoryErr))
	}
	switch {
	case emitters == 0:
		problems = append(problems, fmt.Errorf("%s: %w", owner, ErrMissingEmit))
	case emitters > 1:
		problems = append(problems, fmt.Errorf("%s: %w: set Emit or EmitWithError, not both", owner, ErrInvalidOption))
	}
	if nameErr == nil && directoryErr == nil {
		if err := outputs.claim(filepath.Join(directory, name), owner); err != nil {
			problems = append(problems, err)
		}
	}
	return problems
}

// validateName checks that a file name or stem is non-empty, contains no separator and is
// not "." or "..".
//
// Takes name (string) which is the name to check.
//
// Returns error which wraps ErrInvalidName when the name is unusable.
func validateName(name string) error {
	if name == "" || strings.ContainsAny(name, pathSeparators) || !filepath.IsLocal(name) || name == "." {
		return fmt.Errorf("%w: %q", ErrInvalidName, name)
	}
	return nil
}

// validateDirectory checks that an output directory stays inside the project root. An
// empty directory or "." means the root itself.
//
// Takes directory (string) which is the directory to check.
//
// Returns error which wraps ErrInvalidPath when the directory is absolute or escapes the
// root.
func validateDirectory(directory string) error {
	if directory == "" || filepath.IsLocal(directory) {
		return nil
	}
	return fmt.Errorf("%w: %q must be relative and inside the project root", ErrInvalidPath, directory)
}

// validateConstraint checks that a build constraint expression, when not blank, parses.
//
// Takes constraintText (string) which is the expression without the //go:build prefix.
//
// Returns error which wraps ErrInvalidOption when the expression does not parse.
func validateConstraint(constraintText string) error {
	if strings.TrimSpace(constraintText) == "" {
		if strings.ContainsAny(constraintText, lineBreakCharacters) {
			return fmt.Errorf("%w: build constraint must not contain line breaks", ErrInvalidOption)
		}
		return nil
	}
	_, err := parseBuildConstraint(constraintText)
	return err
}

// isHandlerSymbol accepts an identifier with an optional file-local suffix "<>".
//
// Takes name (string) which is the candidate handler name.
//
// Returns bool which is true when name is a valid handler symbol.
func isHandlerSymbol(name string) bool {
	return token.IsIdentifier(strings.TrimSuffix(name, fileLocalSuffix))
}

// isIdentifier reports whether text is a non-empty sequence of letters, digits and
// underscores that starts with a letter or underscore. Unlike go/token.IsIdentifier it
// accepts Go keywords, which are valid inside assembly labels.
//
// Takes text (string) which is the candidate identifier.
//
// Returns bool which is true when text is an identifier.
func isIdentifier(text string) bool {
	if text == "" {
		return false
	}
	for index, character := range text {
		if !isIdentifierRune(character, index == 0) {
			return false
		}
	}
	return true
}

// isIdentifierRune reports whether character may appear in an identifier at the given
// position.
//
// Takes character (rune) which is the candidate character.
// Takes first (bool) which is true for the first character, where digits are not allowed.
//
// Returns bool which is true when character is a letter or underscore, or a digit when
// not first.
func isIdentifierRune(character rune, first bool) bool {
	if character == '_' || unicode.IsLetter(character) {
		return true
	}
	return !first && unicode.IsDigit(character)
}

// isDataSymbol reports whether symbol can name a DATA and GLOBL table in Go assembly.
//
// The name starts with a letter, underscore or middle dot and continues with letters,
// digits, underscores, middle dots or full stops, optionally followed by the "<>"
// file-local suffix.
//
// Takes symbol (string) which is the candidate table symbol.
//
// Returns bool which is true when symbol is a valid data symbol.
func isDataSymbol(symbol string) bool {
	name := strings.TrimSuffix(symbol, fileLocalSuffix)
	if name == "" {
		return false
	}
	for index, character := range name {
		if character == middleDot || isIdentifierRune(character, index == 0) {
			continue
		}
		if index == 0 || character != '.' {
			return false
		}
	}
	return true
}

// validateCommentText checks that no line of a comment becomes a Go directive once it is
// emitted, such as a //go:build or //+build line that would change which files build.
//
// Takes text (string) which is the comment text, possibly empty.
//
// Returns error which wraps ErrInvalidOption when a line is a directive.
func validateCommentText(text string) error {
	for line := range strings.SplitSeq(text, "\n") {
		if isDirectiveLine(line) {
			return fmt.Errorf("%w: comment line %q must not be a //go: or //+build directive", ErrInvalidOption, line)
		}
	}
	return nil
}

// isDirectiveLine reports whether a comment line is a //go: directive or a legacy
// //+build constraint once surrounding whitespace is removed.
//
// Takes line (string) which is one comment line.
//
// Returns bool which is true for a directive line.
func isDirectiveLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, goDirectivePrefix) || strings.HasPrefix(trimmed, legacyBuildDirectivePrefix)
}

// constraintsAreDisjoint reports whether two files can safely define the same symbol.
//
// The check recognises direct negations and mutually exclusive operating systems. It
// treats all other pairs as overlapping.
//
// Takes first (constraint.Expr) which is one constraint, or nil for none.
// Takes second (constraint.Expr) which is the other constraint, or nil for none.
//
// Returns bool which is true when the constraints are known to be disjoint.
func constraintsAreDisjoint(first constraint.Expr, second constraint.Expr) bool {
	if first == nil || second == nil {
		return false
	}
	if isNegationOf(first, second) || isNegationOf(second, first) {
		return true
	}
	firstTag, firstIsTag := first.(*constraint.TagExpr)
	secondTag, secondIsTag := second.(*constraint.TagExpr)
	if !firstIsTag || !secondIsTag || firstTag.Tag == secondTag.Tag {
		return false
	}
	_, firstExclusive := exclusiveOperatingSystems[firstTag.Tag]
	_, secondExclusive := exclusiveOperatingSystems[secondTag.Tag]
	return firstExclusive && secondExclusive
}

// isNegationOf reports whether negated is written as the negation of expression.
//
// Takes negated (constraint.Expr) which is the candidate negation.
// Takes expression (constraint.Expr) which is the expression it may negate.
//
// Returns bool which is true when negated is !(expression).
func isNegationOf(negated constraint.Expr, expression constraint.Expr) bool {
	not, ok := negated.(*constraint.NotExpr)
	return ok && not.X.String() == expression.String()
}

// parseOptionalBuildConstraint parses a group's effective build constraint, treating a
// blank constraint as none.
//
// Takes constraintText (string) which is the expression without the //go:build prefix.
//
// Returns constraint.Expr which is the parsed expression, or nil for a blank constraint.
// Returns error which wraps ErrInvalidOption when the expression does not parse.
func parseOptionalBuildConstraint(constraintText string) (constraint.Expr, error) {
	if strings.TrimSpace(constraintText) == "" {
		return nil, nil
	}
	return parseBuildConstraint(constraintText)
}

// expandConcreteArchitectures returns the concrete Go target architectures compiled when
// building files for target.
//
// Takes target (Architecture) which may be ArchitecturePPC64X or a concrete target.
//
// Returns []Architecture which lists the concrete architectures.
func expandConcreteArchitectures(target Architecture) []Architecture {
	if target == ArchitecturePPC64X {
		return []Architecture{ArchitecturePPC64, ArchitecturePPC64LE}
	}
	return []Architecture{target}
}

// cleanOutputDirectory normalises an empty output directory to "." for symbol keys.
//
// Takes directory (string) which is the group's OutputDir.
//
// Returns string which is the cleaned relative directory.
func cleanOutputDirectory(directory string) string {
	if directory == "" {
		return "."
	}
	return filepath.Clean(directory)
}

// effectiveBuildConstraint returns the group build constraint active for target.
//
// Takes group (FileGroup[A]) which holds BuildConstraint and ArchBuildConstraint.
// Takes target (Architecture) which is the active target architecture.
//
// Returns string which is the override when present, or group.BuildConstraint otherwise.
func effectiveBuildConstraint[A ArchitecturePort](group FileGroup[A], target Architecture) string {
	if override, ok := group.ArchBuildConstraint[target]; ok {
		return override
	}
	return group.BuildConstraint
}

// countEmitters counts how many emit functions a header or Go file definition sets.
//
// Takes set (...bool) which reports, for each emit function, whether it is set.
//
// Returns int which is the number set.
func countEmitters(set ...bool) int {
	count := 0
	for _, isSet := range set {
		if isSet {
			count++
		}
	}
	return count
}
