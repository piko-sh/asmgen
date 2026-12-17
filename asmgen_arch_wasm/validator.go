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

package asmgen_arch_wasm

import (
	"context"
	"fmt"
	"math"
	"strings"

	"piko.sh/asmast/ast"
	"piko.sh/asmast/diag"
	"piko.sh/asmast/wasmtree"
	"piko.sh/asmgen"
	"piko.sh/asmgen/asmwasm"
	"piko.sh/asmgen/internal/bodyast"
)

const (
	// laneOperandCount is the number of operands a lane or V128Store instruction needs so
	// that its lane or offset reaches the encoder.
	laneOperandCount = 2

	// pseudoFramePointer is the Plan 9 frame-pointer pseudo-register name.
	pseudoFramePointer = "FP"

	// laneCountByte is the number of 8-bit lanes in an I8x16 vector.
	laneCountByte = 16

	// laneCountHalfword is the number of 16-bit lanes in an I16x8 vector.
	laneCountHalfword = 8

	// laneCountWord is the number of 32-bit lanes in an I32x4 or F32x4 vector.
	laneCountWord = 4

	// laneCountDoubleword is the number of 64-bit lanes in an I64x2 or F64x2 vector.
	laneCountDoubleword = 2

	// diagEndWithoutScope is the wasmtree diagnostic message for an unmatched End.
	diagEndWithoutScope = "End without matching Block, Loop or If"

	// diagElseOutsideIf is the wasmtree diagnostic message for Else outside an If.
	diagElseOutsideIf = "Else outside If"

	// diagSecondElse is the wasmtree diagnostic message for a duplicate Else in an If.
	diagSecondElse = "second Else in If"

	// diagWithoutEndSuffix ends the wasmtree diagnostic message for a block that is never
	// closed, such as "Loop without End".
	diagWithoutEndSuffix = " without End"

	// diagBranchDepthPrefix starts the wasmtree diagnostic message for a numeric branch
	// depth beyond the open blocks.
	diagBranchDepthPrefix = "branch depth "

	// diagNestingPrefix starts the wasmtree diagnostic message for a body whose blocks nest
	// deeper than wasmtree.DefaultMaximumNesting.
	diagNestingPrefix = "block nesting exceeds "

	// decimalDigits lists the characters of a decimal integer literal.
	decimalDigits = "0123456789"
)

// validator walks a parsed wasm function tree and collects structural problems.
type validator struct {
	// file is the asmast syntax tree for the handler body.
	file *ast.File

	// tree is the wasmtree structured control-flow view of the handler body.
	tree *wasmtree.Tree

	// enclosingBlocks maps each instruction in tree to the block that directly holds it.
	enclosingBlocks map[*ast.Instruction]*wasmtree.Block

	// problems collects validation errors and counts any omitted diagnostics.
	problems bodyast.Problems
}

// instructionCheck checks one instruction inside its enclosing wasmtree block.
type instructionCheck func(v *validator, line int, block *wasmtree.Block, instruction *ast.Instruction)

var (
	// instructionChecks maps a mnemonic to the check run when it appears.
	instructionChecks = map[string]instructionCheck{
		asmwasm.Call:      (*validator).topLevelCall,
		asmwasm.Br:        (*validator).branchDepth,
		asmwasm.BrIf:      (*validator).branchDepth,
		"BrTable":         (*validator).unparseable,
		asmwasm.V128Store: (*validator).vectorStore,
		asmwasm.V128Const: (*validator).constantHalves,
		asmwasm.F32Const:  (*validator).floatLiteral,
		asmwasm.F64Const:  (*validator).floatLiteral,
	}

	// misencodedInstructions lists instructions Go's encoder accepts but writes without
	// their memory or lane immediates, producing a module the engine rejects.
	misencodedInstructions = map[string]string{
		"V128Load8Splat":  "V128Load then I8x16Splat",
		"V128Load16Splat": "V128Load then I16x8Splat",
		"V128Load32Splat": "a scalar load then I32x4Splat or F32x4Splat",
		"V128Load64Splat": "a scalar load then I64x2Splat or F64x2Splat",
		"V128Load8x8S":    "V128Load then I16x8ExtendLowI8x16S",
		"V128Load8x8U":    "V128Load then I16x8ExtendLowI8x16U",
		"V128Load16x4S":   "V128Load then I32x4ExtendLowI16x8S",
		"V128Load16x4U":   "V128Load then I32x4ExtendLowI16x8U",
		"V128Load32x2S":   "V128Load then I64x2ExtendLowI32x4S",
		"V128Load32x2U":   "V128Load then I64x2ExtendLowI32x4U",
		"V128Load32Zero":  "a scalar load then a ReplaceLane",
		"V128Load64Zero":  "a scalar load then a ReplaceLane",
		"V128Load8Lane":   "a scalar load then I8x16ReplaceLane",
		"V128Load16Lane":  "a scalar load then I16x8ReplaceLane",
		"V128Load32Lane":  "a scalar load then I32x4ReplaceLane",
		"V128Load64Lane":  "a scalar load then I64x2ReplaceLane",
		"V128Store8Lane":  "an ExtractLane then a scalar store",
		"V128Store16Lane": "an ExtractLane then a scalar store",
		"V128Store32Lane": "an ExtractLane then a scalar store",
		"V128Store64Lane": "an ExtractLane then a scalar store",
		"I8x16Shuffle16":  "I8x16Swizzle with a V128Const index table",
	}

	// laneSuffixes are the mnemonic endings of instructions that take a lane index.
	laneSuffixes = []string{"ExtractLane", "ExtractLaneS", "ExtractLaneU", "ReplaceLane"}

	// memoryInstructions lists the scalar and V128Load memory instructions, each of which
	// needs exactly one non-negative offset operand.
	memoryInstructions = map[string]struct{}{
		asmwasm.I32Load: {}, asmwasm.I64Load: {}, asmwasm.F32Load: {}, asmwasm.F64Load: {},
		asmwasm.I32Load8S: {}, asmwasm.I32Load8U: {}, asmwasm.I32Load16S: {}, asmwasm.I32Load16U: {},
		asmwasm.I64Load8S: {}, asmwasm.I64Load8U: {}, asmwasm.I64Load16S: {}, asmwasm.I64Load16U: {},
		asmwasm.I64Load32S: {}, asmwasm.I64Load32U: {}, asmwasm.V128Load: {},
		asmwasm.I32Store: {}, asmwasm.I64Store: {}, asmwasm.F32Store: {}, asmwasm.F64Store: {},
		asmwasm.I32Store8: {}, asmwasm.I32Store16: {}, asmwasm.I64Store8: {}, asmwasm.I64Store16: {},
		asmwasm.I64Store32: {},
	}
)

// topLevelCall checks that a CALL is not inside any scope.
//
// Takes line (int) which is the line of the instruction.
// Takes block (*wasmtree.Block) which is the enclosing block.
func (v *validator) topLevelCall(line int, block *wasmtree.Block, _ *ast.Instruction) {
	if block.Depth == 0 {
		return
	}
	v.problems.Report(line, "CALL inside the %s opened at line %d: Go's wasm assembler allows CALL only at the top level",
		block.Kind, bodyast.Line(v.file, block.Start))
}

// branchDepth checks that a numeric branch depth targets one of the body's own scopes.
//
// A depth at or beyond the body's nesting reaches the blocks Go wraps around every
// function, which jumps into the runtime's resume machinery instead of the author's code.
//
// Takes line (int) which is the line of the instruction.
// Takes block (*wasmtree.Block) which is the enclosing block.
// Takes instruction (*ast.Instruction) which is Br or BrIf.
func (v *validator) branchDepth(line int, block *wasmtree.Block, instruction *ast.Instruction) {
	mnemonic := instruction.Mnemonic
	operands := instruction.Operands
	if len(operands) != 1 {
		v.problems.Report(line, "%s takes exactly one branch target operand", mnemonic)
		return
	}
	if _, isLabel := operands[0].(*ast.LabelReference); isLabel {
		return
	}
	depth, ok := bodyast.ImmediateInt64(operands[0])
	if !ok || depth < 0 {
		v.problems.Report(line, "%s depth %q is not a non-negative integer", mnemonic, v.file.Text(operands[0]))
		return
	}
	if depth >= int64(block.Depth) {
		v.problems.Report(line, "%s $%d escapes the %d enclosing scope(s) of this body", mnemonic, depth, block.Depth)
	}
}

// unparseable rejects an instruction Go's assembler cannot parse from text.
//
// Takes line (int) which is the line of the instruction.
// Takes instruction (*ast.Instruction) which is the unparseable instruction.
func (v *validator) unparseable(line int, _ *wasmtree.Block, instruction *ast.Instruction) {
	v.problems.Report(line, "%s cannot be written in a .s file (the assembler panics); use Body.BrTable", instruction.Mnemonic)
}

// memoryOffset checks that a load or store has one offset the encoder can write.
//
// The offset must be a non-negative 32-bit immediate, a register-relative operand with a
// non-negative 32-bit offset, or a non-negative argument slot.
//
// Takes line (int) which is the line of the instruction.
// Takes mnemonic (string) which is the load or store.
// Takes operands ([]ast.Operand) which are the instruction operands.
func (v *validator) memoryOffset(line int, mnemonic string, operands []ast.Operand) {
	if len(operands) != 1 {
		v.problems.Report(line, "%s needs exactly one offset operand, such as $0 (the assembler panics without one)", mnemonic)
		return
	}
	operand := operands[0]
	text := v.file.Text(operand)
	switch typed := operand.(type) {
	case *ast.Immediate:
		signed := bodyast.Signed(typed.Value)
		if signed < 0 || typed.Value > math.MaxUint32 {
			v.problems.Report(line, "%s offset %s is not an integer from 0 to %d", mnemonic, text, uint64(math.MaxUint32))
		}
	case *ast.Memory:
		if typed.OffsetValue < 0 {
			v.problems.Report(line, "%s offset %s is negative (the encoder panics)", mnemonic, text)
			return
		}
		if typed.Pseudo != pseudoFramePointer && typed.OffsetValue > math.MaxUint32 {
			v.problems.Report(line, "%s offset %s is not an integer from 0 to %d", mnemonic, text, uint64(math.MaxUint32))
		}
	default:
		v.problems.Report(line, "%s offset %s is not an integer from 0 to %d", mnemonic, text, uint64(math.MaxUint32))
	}
}

// vectorStore checks that a V128Store carries $0 as its first operand and a valid offset
// as its second operand.
//
// Takes line (int) which is the line of the instruction.
// Takes instruction (*ast.Instruction) which is V128Store.
func (v *validator) vectorStore(line int, _ *wasmtree.Block, instruction *ast.Instruction) {
	mnemonic := instruction.Mnemonic
	operands := instruction.Operands
	if len(operands) != laneOperandCount {
		v.twoOperands(line, mnemonic, operands)
		return
	}
	v.checkZeroPlaceholder(line, mnemonic, operands[0])
	v.memoryOffset(line, mnemonic, operands[1:])
}

// laneOperation checks that a SIMD lane extract/replace instruction uses two operands
// ($0, $lane) with a lane index in range for the vector shape.
//
// Takes line (int) which is the line of the instruction.
// Takes mnemonic (string) which is the lane instruction.
// Takes operands ([]ast.Operand) which are the instruction operands.
func (v *validator) laneOperation(line int, mnemonic string, operands []ast.Operand) {
	if len(operands) != laneOperandCount {
		v.twoOperands(line, mnemonic, operands)
		return
	}
	v.checkZeroPlaceholder(line, mnemonic, operands[0])
	laneCount := laneCountForMnemonic(mnemonic)
	if laneCount == 0 {
		return
	}
	lane, ok := bodyast.ImmediateInt64(operands[1])
	if !ok || lane < 0 || lane >= int64(laneCount) {
		v.problems.Report(line, "%s lane %s is outside [0, %d]", mnemonic, v.file.Text(operands[1]), laneCount-1)
	}
}

// checkZeroPlaceholder verifies that the leading placeholder operand of a two-operand
// lane or V128Store instruction is $0.
//
// Takes line (int) which is the line of the instruction.
// Takes mnemonic (string) which is the instruction name.
// Takes operand (ast.Operand) which is the first operand.
func (v *validator) checkZeroPlaceholder(line int, mnemonic string, operand ast.Operand) {
	value, ok := bodyast.ImmediateInt64(operand)
	if !ok || value != 0 {
		v.problems.Report(line, "%s first operand %s must be $0", mnemonic, v.file.Text(operand))
	}
}

// twoOperands checks that a lane or V128Store instruction carries its immediate in the
// second operand, where the encoder reads it.
//
// Takes line (int) which is the line of the instruction.
// Takes mnemonic (string) which is the instruction.
// Takes operands ([]ast.Operand) which are the instruction operands.
func (v *validator) twoOperands(line int, mnemonic string, operands []ast.Operand) {
	if len(operands) != laneOperandCount {
		v.problems.Report(line, "%s needs two operands ($0, $immediate): with one the encoder silently uses 0", mnemonic)
	}
}

// constantHalves checks that a V128Const carries both 64-bit halves, low then high.
//
// Takes line (int) which is the line of the instruction.
// Takes instruction (*ast.Instruction) which is V128Const.
func (v *validator) constantHalves(line int, _ *wasmtree.Block, instruction *ast.Instruction) {
	if len(instruction.Operands) != laneOperandCount {
		v.problems.Report(line, "%s needs two operands ($low, $high): the encoder reads the high half from the second", instruction.Mnemonic)
	}
}

// floatLiteral checks that a float constant is written as a float literal rather than a
// bare or parenthesised integer literal.
//
// Takes line (int) which is the line of the instruction.
// Takes instruction (*ast.Instruction) which is F32Const or F64Const.
func (v *validator) floatLiteral(line int, _ *wasmtree.Block, instruction *ast.Instruction) {
	mnemonic := instruction.Mnemonic
	operands := instruction.Operands
	if len(operands) != 1 {
		v.problems.Report(line, "%s takes exactly one operand", mnemonic)
		return
	}
	immediate, ok := operands[0].(*ast.Immediate)
	if !ok {
		return
	}
	text := v.file.Text(immediate)
	if !isDecimalIntegerText(text) {
		v.problems.Report(line, "%s %s is an integer literal (the assembler panics); write a float literal such as $(1.0)",
			mnemonic, text)
		return
	}
	v.problems.Report(line, "%s %s is an integer literal (the assembler panics); write $(%d.0)",
		mnemonic, text, bodyast.Signed(immediate.Value))
}

// checkStatement validates an instruction in a function block.
//
// checkTreeDiagnostics handles structural errors in Block, Loop, If, Else and End.
//
// Takes line (int) which is the one-based line number.
// Takes statement (ast.Statement) which is the parsed statement.
func (v *validator) checkStatement(line int, statement ast.Statement) {
	instruction, isInstruction := statement.(*ast.Instruction)
	if !isInstruction {
		return
	}
	block, inTree := v.enclosingBlocks[instruction]
	if !inTree {
		return
	}
	mnemonic := instruction.Mnemonic
	if check, found := instructionChecks[mnemonic]; found {
		check(v, line, block, instruction)
		return
	}
	if _, found := memoryInstructions[mnemonic]; found {
		v.memoryOffset(line, mnemonic, instruction.Operands)
		return
	}
	if replacement, found := misencodedInstructions[mnemonic]; found {
		v.problems.Report(line, "%s is encoded without its immediates and makes an invalid module; use %s",
			mnemonic, replacement)
		return
	}
	for _, suffix := range laneSuffixes {
		if strings.HasSuffix(mnemonic, suffix) {
			v.laneOperation(line, mnemonic, instruction.Operands)
			return
		}
	}
}

// checkTreeDiagnostics converts every error-severity wasmtree diagnostic into a handler
// validation problem, rewording the scope diagnostics it recognises.
//
// Numeric branch depth diagnostics are skipped because branchDepth reports every such
// depth, and more strictly, with the enclosing scope count.
//
// Takes diagnostics (diag.List) which holds the wasmtree diagnostics.
func (v *validator) checkTreeDiagnostics(diagnostics diag.List) {
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity != diag.SeverityError {
			continue
		}
		line := bodyast.DiagnosticLine(diagnostic)
		message := diagnostic.Message
		switch {
		case message == diagEndWithoutScope:
			v.problems.Report(line, "End with no open Block, Loop or If")
		case message == diagElseOutsideIf:
			v.problems.Report(line, "Else outside an If")
		case message == diagSecondElse:
			v.problems.Report(line, "second Else for the If opened at line %d", v.enclosingIfLine(line))
		case strings.HasSuffix(message, diagWithoutEndSuffix):
			v.problems.Report(line, "%s is never closed with End", strings.TrimSuffix(message, diagWithoutEndSuffix))
		case strings.HasPrefix(message, diagNestingPrefix):
			v.problems.Report(line, "blocks nest deeper than %d levels", wasmtree.DefaultMaximumNesting)
		case strings.HasPrefix(message, diagBranchDepthPrefix):
			continue
		default:
			v.problems.Report(line, "%s", message)
		}
	}
}

// enclosingIfLine finds the opening line of the innermost If block enclosing targetLine.
//
// Takes targetLine (int) which is the one-based body line of a duplicate Else.
//
// Returns int which is the opening line of that If block, or 1 if not found.
func (v *validator) enclosingIfLine(targetLine int) int {
	bestDepth := -1
	bestLine := 1
	wasmtree.Walk(v.tree.Root, func(block *wasmtree.Block) {
		if block.Kind != wasmtree.KindIf || block.Start == nil {
			return
		}
		startLine := bodyast.Line(v.file, block.Start)
		if startLine > targetLine {
			return
		}
		if block.End != nil && bodyast.Line(v.file, block.End) < targetLine {
			return
		}
		if block.Depth > bestDepth {
			bestDepth = block.Depth
			bestLine = startLine
		}
	})
	return bestLine
}

// validateBody checks the emitted handler body for wasm control-flow and operand errors.
//
// Excess problems are counted in a final summary.
//
// Takes body (string) which is the handler text after its TEXT directive.
//
// Returns error which wraps asmgen.ErrHandlerValidation for body problems or
// asmgen.ErrCancelled and the context's cause on cancellation.
func validateBody(ctx context.Context, body string) error {
	file, err := bodyast.Parse(ctx, "wasm", body)
	if err != nil {
		return err
	}
	trees := wasmtree.Build(file)
	if len(trees) != 1 {
		return fmt.Errorf("%w: handler body resolves to %d wasm functions, want exactly 1 (a body must not contain TEXT directives)",
			asmgen.ErrHandlerValidation, len(trees))
	}
	walker := newValidator(file, trees[0])
	walker.checkTreeDiagnostics(walker.tree.Diagnostics)
	if err := bodyast.EachStatement(ctx, file, walker.checkStatement); err != nil {
		return err
	}
	return walker.problems.Err()
}

// newValidator creates a validator for one wasm function tree, indexing the block that
// holds each of its instructions.
//
// Takes file (*ast.File) which is the parsed handler body.
// Takes tree (*wasmtree.Tree) which is the function tree built from file.
//
// Returns *validator which is ready to check statements.
func newValidator(file *ast.File, tree *wasmtree.Tree) *validator {
	enclosingBlocks := make(map[*ast.Instruction]*wasmtree.Block)
	wasmtree.Walk(tree.Root, func(block *wasmtree.Block) {
		for _, instruction := range block.Instructions {
			enclosingBlocks[instruction] = block
		}
	})
	return &validator{file: file, tree: tree, enclosingBlocks: enclosingBlocks, problems: bodyast.Problems{}}
}

// isDecimalIntegerText reports whether an immediate operand is written as a decimal
// integer, optionally signed or parenthesised, such as $16, $-1 or $(0).
//
// Takes text (string) which is the operand source text.
//
// Returns bool which is false for hexadecimal, octal, binary, character and expression
// operands.
func isDecimalIntegerText(text string) bool {
	digits := strings.TrimPrefix(text, "$")
	if inner, found := strings.CutPrefix(digits, "("); found {
		digits, found = strings.CutSuffix(inner, ")")
		if !found {
			return false
		}
	}
	digits = strings.TrimLeft(digits, "+-")
	if digits == "" || (len(digits) > 1 && digits[0] == '0') {
		return false
	}
	return strings.Trim(digits, decimalDigits) == ""
}

// laneCountForMnemonic returns the number of SIMD lanes for a lane instruction prefix.
//
// Takes mnemonic (string) which is the SIMD lane instruction name.
//
// Returns int which is 16, 8, 4, 2, or 0 for unrecognised prefixes.
func laneCountForMnemonic(mnemonic string) int {
	switch {
	case strings.HasPrefix(mnemonic, "I8x16"):
		return laneCountByte
	case strings.HasPrefix(mnemonic, "I16x8"):
		return laneCountHalfword
	case strings.HasPrefix(mnemonic, "I32x4"), strings.HasPrefix(mnemonic, "F32x4"):
		return laneCountWord
	case strings.HasPrefix(mnemonic, "I64x2"), strings.HasPrefix(mnemonic, "F64x2"):
		return laneCountDoubleword
	default:
		return 0
	}
}
