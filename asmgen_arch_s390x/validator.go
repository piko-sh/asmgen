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

package asmgen_arch_s390x

import (
	"context"
	"strconv"
	"strings"

	"piko.sh/asmast/ast"
	"piko.sh/asmgen/asms390x"
	"piko.sh/asmgen/internal/bodyast"
)

const (
	// goarchName is the Go architecture name handler bodies are parsed for.
	goarchName = "s390x"

	// minSignedByte is the lowest signed 8-bit immediate accepted by CMPB* without silent
	// truncation in Go's s390x assembler.
	minSignedByte = -128

	// maxSignedByte is the highest signed 8-bit immediate accepted by CMPB* without silent
	// truncation.
	maxSignedByte = 127

	// maxUnsignedByte is the highest unsigned 8-bit immediate accepted by CMPUB* without
	// silent truncation.
	maxUnsignedByte = 255

	// maxAliasedVectorRegister is V15, the highest vector register aliasing F0-F15.
	maxAliasedVectorRegister = 15

	// twoOperands is the operand count for 2-operand instructions.
	twoOperands = 2

	// threeOperands is the operand count for 3-operand instructions.
	threeOperands = 3

	// hardwareStackPointerName names R15, the hardware stack pointer on s390x.
	hardwareStackPointerName = "R15"

	// linkRegisterName names the s390x link register R14 by its Go alias.
	linkRegisterName = "LR"

	// linkRegisterNumberedName names the s390x link register by its number.
	linkRegisterNumberedName = "R14"

	// goroutinePointerName names R13 in Go s390x assembly.
	goroutinePointerName = "g"

	// generalRegisterPrefix starts every numbered s390x general register name.
	generalRegisterPrefix = "R"

	// pseudoSymbolBase is the Plan 9 static-base pseudo-register name.
	pseudoSymbolBase = "SB"

	// addressPrefix marks a memory operand that yields its address, as in $8(R15).
	addressPrefix = '$'

	// vectorMnemonicPrefix identifies full-width vector mnemonics, while W marks scalar
	// forms.
	vectorMnemonicPrefix = "V"

	// branchIfNotOverflow is Go's BVC mnemonic, which its s390x assembler encodes as a no-op
	// (BRC $0).
	branchIfNotOverflow = "BVC"

	// padAlignment is the PCALIGN pseudo-instruction, which Go's s390x assembler does not
	// support.
	padAlignment = "PCALIGN"
)

var (
	// signedCompareBranchMnemonics lists 3-operand signed compare-and-branch instructions
	// whose operands[1] immediate is silently truncated to int8.
	signedCompareBranchMnemonics = map[string]struct{}{
		asms390x.OperationCompareBranchEqual:          {},
		asms390x.OperationCompareBranchNotEqual:       {},
		asms390x.OperationCompareBranchLess:           {},
		asms390x.OperationCompareBranchLessOrEqual:    {},
		asms390x.OperationCompareBranchGreater:        {},
		asms390x.OperationCompareBranchGreaterOrEqual: {},
	}

	// unsignedCompareBranchMnemonics lists 3-operand unsigned compare-and-branch
	// instructions whose operands[1] immediate is silently truncated to uint8.
	unsignedCompareBranchMnemonics = map[string]struct{}{
		asms390x.OperationCompareUnsignedBranchEqual:          {},
		asms390x.OperationCompareUnsignedBranchNotEqual:       {},
		asms390x.OperationCompareUnsignedBranchLess:           {},
		asms390x.OperationCompareUnsignedBranchLessOrEqual:    {},
		asms390x.OperationCompareUnsignedBranchGreater:        {},
		asms390x.OperationCompareUnsignedBranchGreaterOrEqual: {},
	}

	// signedCompareImmediateBranchMnemonics lists four-operand branches whose third operand
	// the assembler truncates to int8.
	signedCompareImmediateBranchMnemonics = map[string]struct{}{
		asms390x.OperationCompareImmediateBranch64Bits: {},
		asms390x.OperationCompareImmediateBranch32Bits: {},
	}

	// unsignedCompareImmediateBranchMnemonics lists four-operand branches whose third
	// operand the assembler truncates to uint8.
	unsignedCompareImmediateBranchMnemonics = map[string]struct{}{
		asms390x.OperationCompareUnsignedImmediateBranch64Bits: {},
		asms390x.OperationCompareUnsignedImmediateBranch32Bits: {},
	}

	// branchOnCountMnemonics lists BRCT and BRCTG, which decrement operands[0].
	branchOnCountMnemonics = map[string]struct{}{
		asms390x.OperationBranchOnCount32Bits: {},
		asms390x.OperationBranchOnCount64Bits: {},
	}

	// indirectJumpMnemonics lists branch and call mnemonics where R0 or (R0) executes as a
	// no-op.
	indirectJumpMnemonics = map[string]struct{}{
		asms390x.OperationBranch:     {},
		asms390x.OperationBranchLink: {},
		asms390x.OperationCall:       {},
		asms390x.OperationJump:       {},
	}

	// vectorMemoryMnemonics lists vector load and store instructions whose displacement is
	// silently masked to 12 bits [0, 4095] by Go's s390x assembler.
	vectorMemoryMnemonics = map[string]struct{}{
		asms390x.OperationVectorLoad:                                {},
		asms390x.OperationVectorStore:                               {},
		asms390x.OperationVectorLoadWithLength:                      {},
		asms390x.OperationVectorStoreWithLength:                     {},
		asms390x.OperationVectorLoadMultiple:                        {},
		asms390x.OperationVectorStoreMultiple:                       {},
		asms390x.OperationVectorLoadToBlockBoundary:                 {},
		asms390x.OperationVectorLoadLogicalElementAndZeroByte:       {},
		asms390x.OperationVectorLoadLogicalElementAndZeroHalfword:   {},
		asms390x.OperationVectorLoadLogicalElementAndZeroWord:       {},
		asms390x.OperationVectorLoadLogicalElementAndZeroDoubleword: {},
		asms390x.OperationVectorLoadElementByte:                     {},
		asms390x.OperationVectorLoadElementHalfword:                 {},
		asms390x.OperationVectorLoadElementWord:                     {},
		asms390x.OperationVectorLoadElementDoubleword:               {},
		asms390x.OperationVectorStoreElementByte:                    {},
		asms390x.OperationVectorStoreElementHalfword:                {},
		asms390x.OperationVectorStoreElementWord:                    {},
		asms390x.OperationVectorStoreElementDoubleword:              {},
		asms390x.OperationVectorLoadAndReplicate:                    {},
		asms390x.OperationVectorLoadAndReplicateByte:                {},
		asms390x.OperationVectorLoadAndReplicateHalfword:            {},
		asms390x.OperationVectorLoadAndReplicateWord:                {},
		asms390x.OperationVectorLoadAndReplicateDoubleword:          {},
		asms390x.OperationVectorGatherElementWord:                   {},
		asms390x.OperationVectorGatherElementDoubleword:             {},
		asms390x.OperationVectorScatterElementWord:                  {},
		asms390x.OperationVectorScatterElementDoubleword:            {},
		asms390x.OperationVectorStoreRightmostWithLength:            {},
	}

	// shiftMnemonics lists scalar and vector shift and rotate instructions where R0 as the
	// shift register is treated as literal zero by hardware.
	shiftMnemonics = map[string]struct{}{
		asms390x.OperationShiftLeft64Bits:                             {},
		asms390x.OperationShiftRightLogical64Bits:                     {},
		asms390x.OperationShiftRightArithmetic64Bits:                  {},
		asms390x.OperationShiftLeft32Bits:                             {},
		asms390x.OperationShiftRightLogical32Bits:                     {},
		asms390x.OperationShiftRightArithmetic32Bits:                  {},
		asms390x.OperationRotateLeft64Bits:                            {},
		asms390x.OperationRotateLeft32Bits:                            {},
		asms390x.OperationVectorShiftLeftElementByte:                  {},
		asms390x.OperationVectorShiftLeftElementHalfword:              {},
		asms390x.OperationVectorShiftLeftElementWord:                  {},
		asms390x.OperationVectorShiftLeftElementDoubleword:            {},
		asms390x.OperationVectorShiftRightLogicalElementByte:          {},
		asms390x.OperationVectorShiftRightLogicalElementHalfword:      {},
		asms390x.OperationVectorShiftRightLogicalElementWord:          {},
		asms390x.OperationVectorShiftRightLogicalElementDoubleword:    {},
		asms390x.OperationVectorShiftRightArithmeticElementByte:       {},
		asms390x.OperationVectorShiftRightArithmeticElementHalfword:   {},
		asms390x.OperationVectorShiftRightArithmeticElementWord:       {},
		asms390x.OperationVectorShiftRightArithmeticElementDoubleword: {},
		asms390x.OperationVectorRotateLeftElementByte:                 {},
		asms390x.OperationVectorRotateLeftElementHalfword:             {},
		asms390x.OperationVectorRotateLeftElementWord:                 {},
		asms390x.OperationVectorRotateLeftElementDoubleword:           {},
	}

	// z14Mnemonics lists mnemonics requiring FeatureZ14VXE or higher.
	z14Mnemonics = map[string]struct{}{
		asms390x.OperationVectorFloatMaximumDoubleword:               {},
		asms390x.OperationVectorFloatMinimumDoubleword:               {},
		asms390x.OperationVectorFloatMaximumWord:                     {},
		asms390x.OperationVectorFloatMinimumWord:                     {},
		asms390x.OperationVectorFloatMaximumScalarDoubleword:         {},
		asms390x.OperationVectorFloatMinimumScalarDoubleword:         {},
		asms390x.OperationVectorFloatMaximumScalarWord:               {},
		asms390x.OperationVectorFloatMinimumScalarWord:               {},
		asms390x.OperationVectorMultiplySumUnsignedDoubleword:        {},
		asms390x.OperationVectorMultiplySumUnsignedEvenDoubleword:    {},
		asms390x.OperationVectorMultiplySumUnsignedOddDoubleword:     {},
		asms390x.OperationVectorMultiplySumUnsignedEvenOddDoubleword: {},
		asms390x.OperationVectorStoreRightmostWithLength:             {},
		asms390x.OperationCipherMessageWithAuthentication:            {},
	}

	// z15Mnemonics lists mnemonics requiring FeatureZ15VXE2 or higher.
	z15Mnemonics = map[string]struct{}{
		asms390x.OperationComputeDigitalSignatureAuthentication: {},
	}

	// forbiddenRegisters maps reserved s390x GPR names to why user handlers may not use
	// them.
	forbiddenRegisters = map[string]string{
		"R10": "REGTMP (assembler scratch)",
		"R11": "REGTMP2 (assembler/div/dynlink scratch)",
		"R13": "goroutine pointer (must be spelled g, never R13)",
	}

	// atomicMiddleWriteMnemonics lists interlocked-access instructions that write
	// operands[1].
	atomicMiddleWriteMnemonics = map[string]struct{}{
		asms390x.OperationLoadAndAdd32Bits:         {},
		asms390x.OperationLoadAndAdd64Bits:         {},
		asms390x.OperationLoadAndAddUnsigned32Bits: {},
		asms390x.OperationLoadAndAddUnsigned64Bits: {},
		asms390x.OperationLoadAndAnd32Bits:         {},
		asms390x.OperationLoadAndAnd64Bits:         {},
		asms390x.OperationLoadAndOr32Bits:          {},
		asms390x.OperationLoadAndOr64Bits:          {},
		asms390x.OperationLoadAndExclusiveOr32Bits: {},
		asms390x.OperationLoadAndExclusiveOr64Bits: {},
	}

	// compareAndSwapMnemonics lists CS and CSG, which write operands[0] on a mismatch.
	compareAndSwapMnemonics = map[string]struct{}{
		asms390x.OperationCompareAndSwap32Bits: {},
		asms390x.OperationCompareAndSwap64Bits: {},
	}

	// loadMultipleMnemonics lists LMG and LMY, which write a wrapping range of registers.
	loadMultipleMnemonics = map[string]struct{}{
		asms390x.OperationLoadMultiple64Bits: {},
		asms390x.OperationLoadMultiple32Bits: {},
	}

	// addressStackAdjustMnemonics lists the load-address instructions that can adjust R15 by
	// a constant displacement.
	addressStackAdjustMnemonics = map[string]struct{}{
		asms390x.OperationLoadAddress:                 {},
		asms390x.OperationLoadAddressLongDisplacement: {},
	}

	// partialVectorWriteMnemonics lists vector instructions that write one element and leave
	// the rest of the destination register unchanged.
	partialVectorWriteMnemonics = map[string]struct{}{
		asms390x.OperationVectorLoadElementByte:                {},
		asms390x.OperationVectorLoadElementHalfword:            {},
		asms390x.OperationVectorLoadElementWord:                {},
		asms390x.OperationVectorLoadElementDoubleword:          {},
		asms390x.OperationVectorLoadElementImmediateByte:       {},
		asms390x.OperationVectorLoadElementImmediateHalfword:   {},
		asms390x.OperationVectorLoadElementImmediateWord:       {},
		asms390x.OperationVectorLoadElementImmediateDoubleword: {},
		asms390x.OperationVectorLoadFromGeneralByte:            {},
		asms390x.OperationVectorLoadFromGeneralHalfword:        {},
		asms390x.OperationVectorLoadFromGeneralWord:            {},
		asms390x.OperationVectorLoadFromGeneralDoubleword:      {},
	}

	// readModifyWriteFloatMnemonics lists floating-point instructions that read their final
	// operand before writing it, such as FADD Fs, Fd computing Fd = Fd + Fs.
	readModifyWriteFloatMnemonics = map[string]struct{}{
		asms390x.OperationFloatAdd64Bits:              {},
		asms390x.OperationFloatSubtract64Bits:         {},
		asms390x.OperationFloatMultiply64Bits:         {},
		asms390x.OperationFloatDivide64Bits:           {},
		asms390x.OperationFloatAdd32Bits:              {},
		asms390x.OperationFloatSubtract32Bits:         {},
		asms390x.OperationFloatMultiply32Bits:         {},
		asms390x.OperationFloatDivide32Bits:           {},
		asms390x.OperationFloatMultiplyAdd64Bits:      {},
		asms390x.OperationFloatMultiplyAdd32Bits:      {},
		asms390x.OperationFloatMultiplySubtract64Bits: {},
		asms390x.OperationFloatMultiplySubtract32Bits: {},
	}

	// nonWritingMnemonics lists instructions and directives that leave their last operand
	// unchanged.
	nonWritingMnemonics = map[string]struct{}{
		asms390x.OperationCompare64Bits:                          {},
		asms390x.OperationCompareUnsigned64Bits:                  {},
		asms390x.OperationCompare32Bits:                          {},
		asms390x.OperationCompareUnsigned32Bits:                  {},
		asms390x.OperationFloatCompareUnordered:                  {},
		asms390x.OperationFloatCompareOrdered:                    {},
		asms390x.OperationVectorElementCompareByte:               {},
		asms390x.OperationVectorElementCompareHalfword:           {},
		asms390x.OperationVectorElementCompareWord:               {},
		asms390x.OperationVectorElementCompareDoubleword:         {},
		asms390x.OperationVectorElementCompareUnsignedByte:       {},
		asms390x.OperationVectorElementCompareUnsignedHalfword:   {},
		asms390x.OperationVectorElementCompareUnsignedWord:       {},
		asms390x.OperationVectorElementCompareUnsignedDoubleword: {},
		asms390x.OperationCall:                                   {},
		asms390x.OperationReturn:                                 {},
		asms390x.OperationJump:                                   {},
		asms390x.DirectiveData:                                   {},
		asms390x.DirectiveGlobal:                                 {},
		asms390x.DirectiveWord:                                   {},
		asms390x.DirectiveByte:                                   {},
	}
)

// s390xValidator walks a parsed s390x handler body and collects problems.
type s390xValidator struct {
	// file is the asmast syntax tree for the handler body.
	file *ast.File

	// problems collects every validation problem found, in source order.
	problems bodyast.Problems

	// fullVectorWriteLines holds, for each of V0-V15, the line of the latest instruction
	// that wrote the whole register as vector data, or zero when its F alias has since been
	// written or read.
	fullVectorWriteLines [maxAliasedVectorRegister + 1]int

	// featureLevel is the configured IBM Z Vector Facility floor.
	featureLevel FeatureLevel
}

// checkStatement dispatches one parsed statement to all static s390x checks.
//
// Takes line (int) which is the one-based line number inside the handler body.
// Takes statement (ast.Statement) which is a statement from the handler body.
func (v *s390xValidator) checkStatement(line int, statement ast.Statement) {
	switch typed := statement.(type) {
	case *ast.Pcalign:
		v.problems.Report(line, "PCALIGN is unsupported on s390x")
	case *ast.BadStatement:
		if typed.Mnemonic == padAlignment {
			v.problems.Report(line, "PCALIGN is unsupported on s390x")
		}
	case *ast.Instruction:
		v.checkInstruction(line, typed)
	default:
	}
}

// checkInstruction runs all static validation checks on one parsed instruction.
//
// Takes line (int) which is the one-based line number inside the handler body.
// Takes instruction (*ast.Instruction) which is the parsed instruction node.
func (v *s390xValidator) checkInstruction(line int, instruction *ast.Instruction) {
	mnemonic := instruction.Mnemonic
	if mnemonic == branchIfNotOverflow {
		v.problems.Report(line, "BVC silently assembles as a no-op (BRC $0) in Go's s390x assembler; use BRC $14 (ConditionOrdered)")
		return
	}
	v.checkFeatureFloor(line, mnemonic)
	v.checkCompareBranchImmediate(line, mnemonic, instruction.Operands)
	v.checkRegisters(line, mnemonic, instruction.Operands)
	v.checkVectorAliasing(line, mnemonic, instruction.Operands)
	v.checkMemoryAndSpecials(line, mnemonic, instruction.Operands)
}

// checkFeatureFloor enforces FeatureZ14VXE and FeatureZ15VXE2 instruction gates.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
func (v *s390xValidator) checkFeatureFloor(line int, mnemonic string) {
	if _, needsZ14 := z14Mnemonics[mnemonic]; needsZ14 && v.featureLevel < FeatureZ14VXE {
		v.problems.Report(line, "%s requires FeatureZ14VXE or higher (configured %s)", mnemonic, v.featureLevel)
	}
	if _, needsZ15 := z15Mnemonics[mnemonic]; needsZ15 && v.featureLevel < FeatureZ15VXE2 {
		v.problems.Report(line, "%s requires FeatureZ15VXE2 or higher (configured %s)", mnemonic, v.featureLevel)
	}
}

// checkCompareBranchImmediate catches silent 8-bit immediate truncation on 3-operand
// CMPB*/CMPUB* and 4-operand CGIJ/CIJ/CLGIJ/CLIJ.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *s390xValidator) checkCompareBranchImmediate(line int, mnemonic string, operands []ast.Operand) {
	if _, isSigned := signedCompareBranchMnemonics[mnemonic]; isSigned {
		v.checkByteImmediate(line, mnemonic, operands, 1, true)
		return
	}
	if _, isUnsigned := unsignedCompareBranchMnemonics[mnemonic]; isUnsigned {
		v.checkByteImmediate(line, mnemonic, operands, 1, false)
		return
	}
	if _, isSigned := signedCompareImmediateBranchMnemonics[mnemonic]; isSigned {
		v.checkByteImmediate(line, mnemonic, operands, twoOperands, true)
		return
	}
	if _, isUnsigned := unsignedCompareImmediateBranchMnemonics[mnemonic]; isUnsigned {
		v.checkByteImmediate(line, mnemonic, operands, twoOperands, false)
	}
}

// checkByteImmediate reports an immediate operand outside the signed or unsigned 8-bit
// range that Go's s390x assembler silently truncates.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
// Takes immediateIndex (int) which is the index of the immediate operand.
// Takes signed (bool) which selects signed [-128, 127] instead of unsigned [0, 255].
func (v *s390xValidator) checkByteImmediate(line int, mnemonic string, operands []ast.Operand, immediateIndex int, signed bool) {
	if len(operands) <= immediateIndex {
		return
	}
	immediate, isImmediate := bodyast.ImmediateInt64(operands[immediateIndex])
	if !isImmediate {
		return
	}
	if signed && (immediate < minSignedByte || immediate > maxSignedByte) {
		v.problems.Report(line, "%s immediate %d is outside signed 8-bit range [-128, 127] and will be silently truncated",
			mnemonic, immediate)
	}
	if !signed && (immediate < 0 || immediate > maxUnsignedByte) {
		v.problems.Report(line, "%s immediate %d is outside unsigned 8-bit range [0, 255] and will be silently truncated",
			mnemonic, immediate)
	}
}

// checkRegisters checks R10/R11/R13, writes to g, LR and R15, and R0 shift and branch
// hazards.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *s390xValidator) checkRegisters(line int, mnemonic string, operands []ast.Operand) {
	for _, operand := range operands {
		bodyast.OperandRegisters(v.file, operand, func(reference ast.RegisterReference) {
			if reason, forbidden := forbiddenRegisters[reference.Name]; forbidden {
				v.problems.Report(line, "%s is reserved (%s)", reference.Name, reason)
			}
		})
	}
	if _, isShift := shiftMnemonics[mnemonic]; isShift && len(operands) >= twoOperands && bodyast.RegisterName(operands[0]) == registerZero {
		v.problems.Report(line, "%s uses R0 as shift count register (s390x hardware treats R0 as shift 0)", mnemonic)
	}
	if _, isJump := indirectJumpMnemonics[mnemonic]; isJump && len(operands) == 1 && isRegisterZeroBranch(operands[0]) {
		v.problems.Report(line, "%s %s executes as a no-op on s390x; use a non-R0 register", mnemonic, v.file.Text(operands[0]))
	}
	v.checkProtectedWrites(line, mnemonic, operands)
}

// checkProtectedWrites rejects writes to g and LR, non-constant writes to R15, and
// LMG/LMY ranges that clobber reserved registers.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *s390xValidator) checkProtectedWrites(line int, mnemonic string, operands []ast.Operand) {
	if len(operands) == 0 {
		return
	}
	if _, isBranchOnCount := branchOnCountMnemonics[mnemonic]; isBranchOnCount {
		v.checkWrittenRegister(line, mnemonic, operands, bodyast.BareName(v.file, operands[0]))
		return
	}
	if _, isCompareAndSwap := compareAndSwapMnemonics[mnemonic]; isCompareAndSwap {
		v.checkWrittenRegister(line, mnemonic, operands, bodyast.BareName(v.file, operands[0]))
		return
	}
	if _, isAtomicMiddle := atomicMiddleWriteMnemonics[mnemonic]; isAtomicMiddle && len(operands) >= twoOperands {
		v.checkWrittenRegister(line, mnemonic, operands, bodyast.BareName(v.file, operands[1]))
		return
	}
	if _, isLoadMultiple := loadMultipleMnemonics[mnemonic]; isLoadMultiple {
		v.checkLoadMultipleRange(line, mnemonic, operands)
		return
	}
	if isNonWritingMnemonic(mnemonic) {
		return
	}
	v.checkWrittenRegister(line, mnemonic, operands, bodyast.BareName(v.file, operands[len(operands)-1]))
}

// checkWrittenRegister reports a violation if target is g, LR or an invalid R15 write.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
// Takes target (string) which is the destination register being written.
func (v *s390xValidator) checkWrittenRegister(line int, mnemonic string, operands []ast.Operand, target string) {
	switch target {
	case goroutinePointerName:
		v.problems.Report(line, "writing g clobbers the goroutine pointer")
	case linkRegisterName, linkRegisterNumberedName:
		v.problems.Report(line, "writing %s clobbers the link register holding the return address", target)
	case hardwareStackPointerName:
		if !isConstantStackAdjust(v.file, mnemonic, operands) {
			v.problems.Report(line, "writing R15 outside a constant frame adjustment corrupts the stack pointer")
		}
	default:
	}
}

// checkLoadMultipleRange rejects LMG/LMY loads whose register range, which wraps from R15
// to R0, spans R10, R11, R13 (g), R14 (LR) or R15.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is LMG or LMY.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *s390xValidator) checkLoadMultipleRange(line int, mnemonic string, operands []ast.Operand) {
	if len(operands) != threeOperands {
		return
	}
	firstName, lastName := bodyast.RegisterName(operands[1]), bodyast.RegisterName(operands[2])
	start, startErr := parseGeneralRegister(firstName)
	end, endErr := parseGeneralRegister(lastName)
	if startErr != nil || endErr != nil {
		return
	}
	for registerNumber := int(start); ; registerNumber = (registerNumber + 1) % generalRegisterBankSize {
		registerText := generalRegisterPrefix + strconv.Itoa(registerNumber)
		if reason, forbidden := forbiddenRegisters[registerText]; forbidden {
			v.problems.Report(line, "%s range %s..%s clobbers reserved %s (%s)", mnemonic, firstName, lastName, registerText, reason)
		}
		if registerNumber == linkRegisterNumber {
			v.problems.Report(line, "%s range %s..%s overwrites the link register R14", mnemonic, firstName, lastName)
		}
		if registerNumber == maxGeneralRegisterNumber {
			v.problems.Report(line, "%s range %s..%s overwrites stack pointer R15", mnemonic, firstName, lastName)
		}
		if registerNumber == int(end) {
			return
		}
	}
}

// checkVectorAliasing reports a read of Fk while Vk still holds vector data written by a
// full-width vector instruction.
//
// F0-F15 alias the high 64 bits of V0-V15, so such a read sees only one lane of the
// vector. Scalar W-form instructions, element inserts and FPR writes update the alias and
// are not reported, which keeps idiomatic code that mixes Fk and W-form Vk accepted.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *s390xValidator) checkVectorAliasing(line int, mnemonic string, operands []ast.Operand) {
	if len(operands) == 0 {
		return
	}
	lastIndex := len(operands) - 1
	writesLast := !isNonWritingMnemonic(mnemonic)
	_, readsLast := readModifyWriteFloatMnemonics[mnemonic]
	for index, operand := range operands {
		number, isFloatingPoint := floatingPointRegisterNumber(bodyast.RegisterName(operand))
		if isFloatingPoint && (index != lastIndex || !writesLast || readsLast) {
			v.checkFloatingPointRead(line, number)
		}
	}
	if !writesLast {
		return
	}
	if mnemonic == asms390x.OperationVectorLoadMultiple {
		v.recordVectorRangeWrite(line, operands)
		return
	}
	destination := bodyast.RegisterName(operands[lastIndex])
	if number, isFloatingPoint := floatingPointRegisterNumber(destination); isFloatingPoint {
		v.fullVectorWriteLines[number] = 0
		return
	}
	number, isLowVector := lowVectorRegisterNumber(destination)
	if !isLowVector {
		return
	}
	v.fullVectorWriteLines[number] = 0
	if isFullVectorWrite(mnemonic) {
		v.fullVectorWriteLines[number] = line
	}
}

// checkFloatingPointRead reports a read of F<number> that follows a full-width vector
// write of V<number>, once per write.
//
// Takes line (int) which is the one-based line number of the read.
// Takes number (int) which is the floating-point register number in [0, 15].
func (v *s390xValidator) checkFloatingPointRead(line int, number int) {
	writeLine := v.fullVectorWriteLines[number]
	if writeLine == 0 {
		return
	}
	v.fullVectorWriteLines[number] = 0
	v.problems.Report(line, "F%d is read after line %d wrote V%d as a full vector, but F%d holds only its high 64 bits on s390x; keep vector data in V16-V31",
		number, writeLine, number, number)
}

// recordVectorRangeWrite records a full-width write for every register V0-V15 in a VLM
// range [first..last].
//
// Takes line (int) which is the one-based line number.
// Takes operands ([]ast.Operand) which are the parsed VLM operands.
func (v *s390xValidator) recordVectorRangeWrite(line int, operands []ast.Operand) {
	if len(operands) != threeOperands {
		return
	}
	start, startErr := parseVectorRegister(bodyast.RegisterName(operands[1]))
	end, endErr := parseVectorRegister(bodyast.RegisterName(operands[2]))
	if startErr != nil || endErr != nil || start > end {
		return
	}
	for registerNumber := int(start); registerNumber <= int(end) && registerNumber <= maxAliasedVectorRegister; registerNumber++ {
		v.fullVectorWriteLines[registerNumber] = line
	}
}

// checkMemoryAndSpecials checks R0 base/index, 12-bit vector displacements, MOVHBR
// register-to-register, FLOGR destination rules, VLVGG/VLGVG lane bounds and LARL odd
// offsets.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *s390xValidator) checkMemoryAndSpecials(line int, mnemonic string, operands []ast.Operand) {
	if mnemonic == asms390x.OperationMove16BitsByteReversed && len(operands) == twoOperands &&
		!isMemoryOperand(operands[0]) && !isMemoryOperand(operands[1]) {
		v.problems.Report(line, "MOVHBR does not support register-to-register operands on s390x")
	}
	if mnemonic == asms390x.OperationFindLeftmostOne && len(operands) == twoOperands &&
		!isValidFindLeftmostOneDestination(bodyast.RegisterName(operands[1])) {
		v.problems.Report(line, "FLOGR destination %s must be an even GPR in R0..R8 (clobbers Rd+1)", v.file.Text(operands[1]))
	}
	if mnemonic == asms390x.OperationVectorLoadFromGeneralDoubleword ||
		mnemonic == asms390x.OperationVectorExtractToGeneralDoubleword {
		v.checkDoublewordLane(line, mnemonic, operands)
	}
	if mnemonic == asms390x.OperationLoadAddressRelativeLong && len(operands) >= 1 {
		if memory, ok := operands[0].(*ast.Memory); ok && memory.Symbol != nil && memory.OffsetValue%2 != 0 {
			v.problems.Report(line, "LARL symbol offset %d must be even on s390x", memory.OffsetValue)
		}
	}
	_, isVectorMemory := vectorMemoryMnemonics[mnemonic]
	for _, operand := range operands {
		v.checkMemoryOperand(line, mnemonic, operand, isVectorMemory)
	}
}

// checkDoublewordLane validates that VLVGG and VLGVG use lane 0 or 1 and never R0 index.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is VLVGG or VLGVG.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *s390xValidator) checkDoublewordLane(line int, mnemonic string, operands []ast.Operand) {
	if len(operands) != threeOperands {
		return
	}
	if bodyast.RegisterName(operands[0]) == registerZero {
		v.problems.Report(line, "%s index register cannot be R0 (s390x hardware treats R0 as 0)", mnemonic)
		return
	}
	if lane, isImmediate := bodyast.ImmediateInt64(operands[0]); isImmediate && (lane < 0 || lane > maxDoublewordLane) {
		v.problems.Report(line, "%s lane %d out of range [0, 1]; the element index is encoded unchanged and the result is unpredictable",
			mnemonic, lane)
	}
}

// checkMemoryOperand inspects one memory operand (including $displacement(Rx)
// load-address forms) for R0 base/index and 12-bit vector displacement bounds.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operand (ast.Operand) which is the candidate operand.
// Takes isVectorMemory (bool) which is true for VL/VST and related 12-bit vector ops.
func (v *s390xValidator) checkMemoryOperand(line int, mnemonic string, operand ast.Operand, isVectorMemory bool) {
	memory, ok := operand.(*ast.Memory)
	if !ok || memory.Pseudo == pseudoSymbolBase {
		return
	}
	if memory.Base != nil && memory.Base.Name == registerZero {
		v.problems.Report(line, "memory operand %s uses R0 as base (s390x hardware treats R0 as literal 0)", v.file.Text(operand))
	}
	if memory.Index != nil && memory.Index.Name == registerZero {
		v.problems.Report(line, "memory operand %s uses R0 as index (s390x hardware treats R0 as literal 0)", v.file.Text(operand))
	}
	if isVectorMemory && (memory.OffsetValue < 0 || memory.OffsetValue > maxVectorDisplacement) {
		v.problems.Report(line, "%s displacement %d is outside 12-bit range [0, 4095] and will be silently masked",
			mnemonic, memory.OffsetValue)
	}
}

// validateBody checks the emitted handler body for instruction and register errors.
//
// Excess problems are counted in a final summary.
//
// Takes body (string) which is the handler text after its TEXT directive.
// Takes featureLevel (FeatureLevel) which is the minimum IBM Z Vector Facility floor.
//
// Returns error which wraps asmgen.ErrHandlerValidation for body problems or
// asmgen.ErrCancelled and the context's cause on cancellation.
func validateBody(ctx context.Context, body string, featureLevel FeatureLevel) error {
	file, err := bodyast.Parse(ctx, goarchName, body)
	if err != nil {
		return err
	}
	walker := &s390xValidator{
		file:                 file,
		problems:             bodyast.Problems{},
		fullVectorWriteLines: [maxAliasedVectorRegister + 1]int{},
		featureLevel:         featureLevel,
	}
	if err := bodyast.EachStatement(ctx, file, walker.checkStatement); err != nil {
		return err
	}
	return walker.problems.Err()
}

// isMemoryOperand reports whether operand is a memory addressing node.
//
// Takes operand (ast.Operand) which is the candidate operand.
//
// Returns bool which is true for *ast.Memory.
func isMemoryOperand(operand ast.Operand) bool {
	_, ok := operand.(*ast.Memory)
	return ok
}

// isRegisterZeroBranch reports whether operand is R0 or (R0) on an indirect branch.
//
// Takes operand (ast.Operand) which is the branch target operand.
//
// Returns bool which is true for R0 or (R0).
func isRegisterZeroBranch(operand ast.Operand) bool {
	if bodyast.RegisterName(operand) == registerZero {
		return true
	}
	memory, ok := operand.(*ast.Memory)
	return ok && memory.Base != nil && memory.Base.Name == registerZero && memory.Index == nil && memory.Offset == nil && memory.Symbol == nil
}

// isNonWritingMnemonic reports whether mnemonic does not write its final operand.
//
// Takes mnemonic (string) which is the instruction or directive name.
//
// Returns bool which is true for branches, compares, calls, returns and data directives.
func isNonWritingMnemonic(mnemonic string) bool {
	if strings.HasPrefix(mnemonic, branchPrefix) {
		return true
	}
	_, nonWriting := nonWritingMnemonics[mnemonic]
	return nonWriting
}

// isFullVectorWrite reports whether mnemonic writes its whole destination vector
// register.
//
// Takes mnemonic (string) which is the instruction name.
//
// Returns bool which is true for V-prefixed instructions other than element inserts.
func isFullVectorWrite(mnemonic string) bool {
	if !strings.HasPrefix(mnemonic, vectorMnemonicPrefix) {
		return false
	}
	_, partial := partialVectorWriteMnemonics[mnemonic]
	return !partial
}

// floatingPointRegisterNumber returns the number of an F0-F15 register name.
//
// Takes name (string) which is the candidate register spelling.
//
// Returns int which is the register number in [0, 15].
// Returns bool which is true when name is a floating-point register.
func floatingPointRegisterNumber(name string) (int, bool) {
	return bodyast.RegisterInBank(s390xTables, name, "F", "F0", floatingPointBankSize)
}

// lowVectorRegisterNumber returns the number of a V0-V15 register name, the vector
// registers that alias F0-F15.
//
// Takes name (string) which is the candidate register spelling.
//
// Returns int which is the register number in [0, 15].
// Returns bool which is true when name is one of V0-V15.
func lowVectorRegisterNumber(name string) (int, bool) {
	number, ok := bodyast.RegisterInBank(s390xTables, name, "V", "V0", vectorRegisterBankSize)
	return number, ok && number <= maxAliasedVectorRegister
}

// isConstantStackAdjust reports whether ADD, SUB, MOVD, LA or LAY adjusts R15 by a
// constant.
//
// Takes file (*ast.File) which supplies the token stream for bad operands.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
//
// Returns bool which is true for valid constant frame-pointer adjustments.
func isConstantStackAdjust(file *ast.File, mnemonic string, operands []ast.Operand) bool {
	if mnemonic == asms390x.OperationAdd64Bits || mnemonic == asms390x.OperationSubtract64Bits {
		if !bodyast.IsImmediate(operands[0]) {
			return false
		}
		if len(operands) == twoOperands {
			return bodyast.BareName(file, operands[1]) == hardwareStackPointerName
		}
		return len(operands) == threeOperands && bodyast.BareName(file, operands[1]) == hardwareStackPointerName &&
			bodyast.BareName(file, operands[2]) == hardwareStackPointerName
	}
	_, isLoadAddress := addressStackAdjustMnemonics[mnemonic]
	if !isLoadAddress && mnemonic != asms390x.OperationMove64Bits {
		return false
	}
	if len(operands) != twoOperands || bodyast.BareName(file, operands[1]) != hardwareStackPointerName {
		return false
	}
	memory, ok := operands[0].(*ast.Memory)
	if !ok || memory.Index != nil || memory.Base == nil || memory.Base.Name != hardwareStackPointerName {
		return false
	}
	return isLoadAddress || memory.Prefix == addressPrefix
}
