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

package bodyast

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"piko.sh/asmast"
	"piko.sh/asmast/arch"
	"piko.sh/asmast/ast"
	"piko.sh/asmast/diag"
	"piko.sh/asmast/preprocess"
	"piko.sh/asmast/token"
	"piko.sh/asmgen"
	"piko.sh/safeconv"
)

const (
	// syntheticFilename names the virtual source file used when parsing one handler body.
	syntheticFilename = "handler.s"

	// syntheticHeader wraps a handler body in a single-line TEXT directive so asmast passes
	// such as resolve and wasmtree see a complete function.
	syntheticHeader = "TEXT \xc2\xb7_handler(SB), $0\n"

	// syntheticHeaderLines is the number of leading lines prepended by syntheticHeader.
	syntheticHeaderLines = 1

	// maximumBodyBytes caps the size of one handler body accepted for parsing.
	maximumBodyBytes = 16 << 20

	// maximumProblems limits individual diagnostics before the summary of omitted problems.
	maximumProblems = 100

	// cancellationCheckInterval is how many statements EachStatement visits between context
	// cancellation checks.
	cancellationCheckInterval = 64

	// immediatePrefix opens an immediate constant operand, as in $16.
	immediatePrefix = '$'
)

// Problems collects the validation problems found in one handler body.
//
// It keeps the first maximumProblems problems and counts the rest. The zero value is
// ready to use.
type Problems struct {
	// kept holds the problems reported individually, in report order.
	kept []error

	// omitted counts the problems reported after the cap was reached.
	omitted int
}

// Report records a problem at a one-based line of the handler body.
//
// Takes line (int) which is the one-based line number inside the handler body.
// Takes format (string) which is the fmt format of the message.
// Takes arguments (...any) which are the format arguments.
func (p *Problems) Report(line int, format string, arguments ...any) {
	if len(p.kept) >= maximumProblems {
		p.omitted++
		return
	}
	p.kept = append(p.kept, fmt.Errorf("%w: line %d: %s", asmgen.ErrHandlerValidation, line, fmt.Sprintf(format, arguments...)))
}

// ReportDiagnostics records every error-severity diagnostic as a problem at its handler
// body line. Warnings and notes are ignored.
//
// Takes diagnostics (diag.List) which holds asmast or wasmtree diagnostics for a file
// returned by Parse.
func (p *Problems) ReportDiagnostics(diagnostics diag.List) {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == diag.SeverityError {
			p.Report(DiagnosticLine(diagnostic), "%s", diagnostic.Message)
		}
	}
}

// Len returns the number of problems reported, including those beyond the cap.
//
// Returns int which is the total problem count.
func (p *Problems) Len() int {
	return len(p.kept) + p.omitted
}

// Err joins the reported problems into one error.
//
// Returns error which joins every kept problem, each wrapping
// asmgen.ErrHandlerValidation, followed by a summary of the omitted count when the cap
// was reached, or nil when no problem was reported.
func (p *Problems) Err() error {
	if p.omitted == 0 {
		return errors.Join(p.kept...)
	}
	summary := fmt.Errorf("%w: and %d more problems", asmgen.ErrHandlerValidation, p.omitted)
	return errors.Join(append(slices.Clip(p.kept), summary)...)
}

// Parse checks a handler body in tolerant mode without access to host files.
//
// Bundled headers remain available. Error diagnostics reject the whole body because
// preprocessing may have stopped before the last statement.
//
// Takes goarch (string) which is the concrete Go architecture name, such as "ppc64le",
// "s390x" or "wasm".
// Takes body (string) which is the handler text without its TEXT directive.
//
// Returns *ast.File which holds the parsed syntax tree, or nil on error.
// Returns error which wraps asmgen.ErrHandlerValidation when the body is too large,
// goarch is unknown or the parse reports error-severity diagnostics, or which wraps
// asmgen.ErrCancelled and the context's cause when ctx ends first.
func Parse(ctx context.Context, goarch string, body string) (*ast.File, error) {
	if err := CheckCancelled(ctx); err != nil {
		return nil, err
	}
	if len(body) > maximumBodyBytes {
		return nil, fmt.Errorf("%w: handler body is %d bytes, limit %d", asmgen.ErrHandlerValidation, len(body), maximumBodyBytes)
	}
	var builder strings.Builder
	builder.Grow(len(syntheticHeader) + len(body) + 1)
	builder.WriteString(syntheticHeader)
	builder.WriteString(body)
	if !strings.HasSuffix(body, "\n") {
		builder.WriteByte('\n')
	}
	file, err := asmast.ParseFile(
		ctx,
		syntheticFilename,
		[]byte(builder.String()),
		asmast.WithGOARCH(goarch),
		asmast.WithTolerant(),
		asmast.WithOpener(preprocess.MapOpener{}),
	)
	if cancelled := CheckCancelled(ctx); cancelled != nil {
		return nil, cancelled
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", asmgen.ErrHandlerValidation, err)
	}
	var problems Problems
	problems.ReportDiagnostics(file.Diagnostics)
	if err := problems.Err(); err != nil {
		return nil, err
	}
	return file, nil
}

// EachStatement visits body statements in order with one-based line numbers.
//
// Cancellation is checked before the first visit and periodically thereafter. A nil
// visitor panics if a statement is visited.
//
// Takes file (*ast.File) which is the file returned by Parse.
// Takes visit (func(line int, statement ast.Statement)) which checks one statement.
//
// Returns error which wraps asmgen.ErrCancelled and the context's cause if a check
// detects cancellation.
func EachStatement(ctx context.Context, file *ast.File, visit func(line int, statement ast.Statement)) error {
	for index, statement := range Statements(file) {
		if index%cancellationCheckInterval == 0 {
			if err := CheckCancelled(ctx); err != nil {
				return err
			}
		}
		visit(Line(file, statement), statement)
	}
	return nil
}

// CheckCancelled reports whether ctx has ended, for validators that walk a body in their
// own order.
//
// Returns error which wraps asmgen.ErrCancelled and the context's cause when ctx has
// ended, or nil otherwise.
func CheckCancelled(ctx context.Context) error {
	if ctx.Err() == nil {
		return nil
	}
	return fmt.Errorf("%w: %w", asmgen.ErrCancelled, context.Cause(ctx))
}

// Statements returns the parsed statements belonging to the handler body, excluding the
// synthetic TEXT header added by Parse.
//
// Takes file (*ast.File) which is the file returned by Parse.
//
// Returns []ast.Statement which shares the statement slice with file or is nil when the
// body is empty.
func Statements(file *ast.File) []ast.Statement {
	if file == nil || len(file.Statements) <= 1 {
		return nil
	}
	return file.Statements[1:]
}

// Line returns the one-based line number of node inside the original handler body,
// subtracting the synthetic TEXT header line.
//
// Takes file (*ast.File) which is the file returned by Parse.
// Takes node (ast.Node) which is the AST node to locate.
//
// Returns int which is the one-based line number within the handler body.
func Line(file *ast.File, node ast.Node) int {
	if file == nil || node == nil {
		return 1
	}
	return max(1, file.Location(node).Start().Line-syntheticHeaderLines)
}

// DiagnosticLine returns the one-based handler body line of a diagnostic reported for a
// file returned by Parse, subtracting the synthetic TEXT header line.
//
// Takes diagnostic (diag.Diagnostic) which is an asmast or wasmtree diagnostic.
//
// Returns int which is the one-based line number within the handler body.
func DiagnosticLine(diagnostic diag.Diagnostic) int {
	return max(1, diagnostic.Location.Start().Line-syntheticHeaderLines)
}

// RegisterName returns the spelling of a bare register operand.
//
// Takes operand (ast.Operand) which is the candidate operand.
//
// Returns string which is the register name, or "" when operand is not an *ast.Register.
func RegisterName(operand ast.Operand) string {
	register, ok := operand.(*ast.Register)
	if !ok {
		return ""
	}
	return register.Name
}

// IsImmediate reports whether operand is a $-prefixed immediate constant.
//
// Takes operand (ast.Operand) which is the candidate operand.
//
// Returns bool which is true for an *ast.Immediate written with a '$' prefix.
func IsImmediate(operand ast.Operand) bool {
	immediate, ok := operand.(*ast.Immediate)
	return ok && immediate.Prefix == immediatePrefix
}

// OperandsReferenceRegister reports whether any operand refers to the named register,
// directly, as a memory base or index, or inside a bad operand.
//
// Takes file (*ast.File) which supplies the token stream for bad operands.
// Takes operands ([]ast.Operand) which are the instruction's operands.
// Takes target (string) which is the exact register name, such as "R31".
//
// Returns bool which is true when target appears in any operand.
func OperandsReferenceRegister(file *ast.File, operands []ast.Operand, target string) bool {
	found := false
	for _, operand := range operands {
		OperandRegisters(file, operand, func(reference ast.RegisterReference) {
			if reference.Name == target {
				found = true
			}
		})
		if found {
			return true
		}
	}
	return false
}

// ImmediateInt64 extracts a signed 64-bit integer from an immediate operand.
//
// Takes operand (ast.Operand) which is the parsed operand node.
//
// Returns int64 which is the signed two's-complement value.
// Returns bool which is true when operand is an *ast.Immediate.
func ImmediateInt64(operand ast.Operand) (int64, bool) {
	immediate, ok := operand.(*ast.Immediate)
	if !ok {
		return 0, false
	}
	return Signed(immediate.Value), true
}

// ImmediateUint64 extracts an unsigned 64-bit integer from an immediate operand.
//
// Takes operand (ast.Operand) which is the parsed operand node.
//
// Returns uint64 which is the unsigned value.
// Returns bool which is true when operand is an *ast.Immediate.
func ImmediateUint64(operand ast.Operand) (uint64, bool) {
	immediate, ok := operand.(*ast.Immediate)
	if !ok {
		return 0, false
	}
	return immediate.Value, true
}

// Signed converts a uint64 constant bit pattern to its two's-complement int64 value.
//
// Takes value (uint64) which is the unsigned 64-bit value.
//
// Returns int64 which holds the same two's-complement bit pattern.
func Signed(value uint64) int64 {
	if value > math.MaxInt64 {
		return -safeconv.Uint64ToInt64(^value) - 1
	}
	return safeconv.Uint64ToInt64(value)
}

// RegisterInBank looks up name in tables and returns its zero-based bank index when name
// has the given spelling prefix and falls within [baseName, baseName+count).
//
// Takes tables (*arch.Tables) which supplies the architecture's register table.
// Takes name (string) which is the register spelling.
// Takes prefix (string) which is the required prefix, such as "R", "F", "V" or "VS".
// Takes baseName (string) which is the zero register of the bank, such as "R0" or "VS0".
// Takes count (int) which is the number of registers in the bank.
//
// Returns int which is the zero-based register index in [0, count).
// Returns bool which is true when name belongs to that bank.
func RegisterInBank(tables *arch.Tables, name string, prefix string, baseName string, count int) (int, bool) {
	if tables == nil {
		return 0, false
	}
	trimmed := strings.TrimSpace(name)
	if !strings.HasPrefix(trimmed, prefix) {
		return 0, false
	}
	register, present := tables.Registers[trimmed]
	if !present {
		return 0, false
	}
	base, hasBase := tables.Registers[baseName]
	if !hasBase {
		return 0, false
	}
	offset := int(register - base)
	if offset < 0 || offset >= count {
		return 0, false
	}
	return offset, true
}

// BareName returns the register spelling of an *ast.Register operand, or the single
// identifier spelling of a bare unresolved register alias (such as R30 on ppc64 or R13/SP
// on s390x, which the Go assembler rejects as a bad or bare-symbol operand).
//
// Takes file (*ast.File) which supplies the token stream for bad operands.
// Takes operand (ast.Operand) which is the candidate operand.
//
// Returns string which is the register or single-identifier name, or "".
func BareName(file *ast.File, operand ast.Operand) string {
	switch typed := operand.(type) {
	case *ast.Register:
		return typed.Name
	case *ast.BadOperand:
		if file == nil {
			return ""
		}
		tokens := file.TokensOf(typed)
		if len(tokens) == 1 && tokens[0].Kind == token.Identifier {
			return tokens[0].Value()
		}
	case *ast.Memory:
		if isBareSymbolMemory(typed) {
			return typed.Symbol.Name
		}
	default:
	}
	return ""
}

// OperandRegisters visits every register reference that appears directly in operand,
// including bare registers, memory base or index registers, and identifier tokens inside
// a bad operand (such as 0(R13) where the Go assembler rejects R13).
//
// Takes file (*ast.File) which supplies the token stream for bad operands.
// Takes operand (ast.Operand) which is the operand to inspect.
// Takes visit (func(ast.RegisterReference)) which is called for each register reference.
func OperandRegisters(file *ast.File, operand ast.Operand, visit func(ast.RegisterReference)) {
	switch typed := operand.(type) {
	case *ast.Register:
		visit(typed.RegisterReference)
	case *ast.Memory:
		if typed.Base != nil {
			visit(*typed.Base)
		}
		if typed.Index != nil {
			visit(*typed.Index)
		}
		if isBareSymbolMemory(typed) {
			visit(ast.RegisterReference{
				Name:     typed.Symbol.Name,
				Range:    typed.Range,
				Number:   -1,
				Register: 0,
			})
		}
	case *ast.RegisterPair:
		visit(typed.First)
		visit(typed.Second)
	case *ast.ShiftedRegister:
		visit(typed.Register)
		if typed.Base != nil {
			visit(*typed.Base)
		}
		if typed.CountRegister != nil {
			visit(*typed.CountRegister)
		}
	case *ast.ExtendedRegister:
		visit(typed.Register)
	case *ast.BadOperand:
		visitBadOperandIdentifiers(file, typed, visit)
	default:
	}
}

// isBareSymbolMemory reports whether memory is an unaddressed bare identifier (which
// occurs in tolerant mode after an earlier error on the same line suppresses a second
// diagnostic for a rejected register alias such as SP or R30).
//
// Takes memory (*ast.Memory) which is the parsed memory node.
//
// Returns bool which is true for a bare symbol with no base, index, offset or prefix.
func isBareSymbolMemory(memory *ast.Memory) bool {
	return memory.Symbol != nil &&
		memory.Base == nil &&
		memory.Index == nil &&
		memory.Pseudo == "" &&
		memory.Offset == nil &&
		memory.Prefix == 0
}

// visitBadOperandIdentifiers reports every identifier token inside a bad operand so
// validators still catch forbidden register aliases rejected by the Go assembler.
//
// Takes file (*ast.File) which supplies the token stream.
// Takes operand (*ast.BadOperand) which is the bad operand node.
// Takes visit (func(ast.RegisterReference)) which receives each identifier reference.
func visitBadOperandIdentifiers(file *ast.File, operand *ast.BadOperand, visit func(ast.RegisterReference)) {
	if file == nil {
		return
	}
	for _, current := range file.TokensOf(operand) {
		if current.Kind == token.Identifier {
			visit(ast.RegisterReference{
				Name:     current.Value(),
				Range:    operand.Range,
				Number:   -1,
				Register: 0,
			})
		}
	}
}
