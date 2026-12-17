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

package asmgen_arch_ppc64

import (
	"context"

	"piko.sh/asmast/ast"
	"piko.sh/asmgen"
	"piko.sh/asmgen/asmppc64"
	"piko.sh/asmgen/internal/bodyast"
)

const (
	// registerTempName is R31, reserved as REGTMP by Go's ppc64 assembler.
	registerTempName = "R31"

	// dsFormAlignment is the displacement multiple required by DS-form MOVD/MOVW/MOVDU.
	dsFormAlignment = 4

	// dsFormMinimumDisplacement is the lowest 16-bit signed DS-form displacement.
	dsFormMinimumDisplacement = -32768

	// dsFormMaximumDisplacement is the highest 16-bit signed DS-form displacement.
	dsFormMaximumDisplacement = 32767

	// dqFormAlignment is the displacement multiple required by DQ-form LXV/STXV/LXVP/STXVP.
	dqFormAlignment = 16

	// wrapMaskEndpoints matches a 32-bit RLWNM/RLWMI mask whose MSB and LSB are both 1.
	wrapMaskEndpoints uint32 = 0x80000001

	// fullMask32 is the non-wrapping full 32-bit mask (mb=0, me=31).
	fullMask32 uint32 = 0xffffffff

	// twoOperands is the operand count of 2-operand instructions.
	twoOperands = 2

	// threeOperands is the operand count of 3-operand instructions.
	threeOperands = 3

	// fourOperands is the operand count of 4-operand instructions.
	fourOperands = 4

	// fiveOperands is the operand count of 5-operand instructions such as RLWNM with mb/me.
	fiveOperands = 5

	// vectorPairStride is the register number step between LXVP/STXVP pairs, which must
	// start at an even VSX register.
	vectorPairStride = 2

	// stackPointerRegister is R1, the PowerPC hardware stack pointer.
	stackPointerRegister = "R1"

	// stackPointerAlias is SP, the virtual stack pointer alias.
	stackPointerAlias = "SP"

	// goroutineRegisterAlias is g, Go's assembler spelling of R30.
	goroutineRegisterAlias = "g"

	// dataSizeHalfword is the 2-byte DATA width.
	dataSizeHalfword = 2

	// dataSizeWord is the 4-byte DATA width.
	dataSizeWord = 4

	// dataSizeDoubleword is the 8-byte DATA width.
	dataSizeDoubleword = 8

	// constantPrefix marks an immediate constant or address operand, such as $8 or
	// $symbol(SB).
	constantPrefix = '$'
)

var (
	// forbiddenMnemonics maps common non-Plan-9 mnemonics to their Go ppc64 replacements.
	forbiddenMnemonics = map[string]string{
		"RLWINM": "RLWNM",
		"MTCTR":  "MOVD Rx, CTR",
		"BCTR":   "BR (CTR)",
		"BLR":    "RET",
		"B":      "BR",
		"BLO":    "CMPU followed by BLT",
		"BHI":    "CMPU followed by BGT",
		"BHS":    "CMPU followed by BGE",
		"BLS":    "CMPU followed by BLE",
	}

	// reservedWriteRegisters lists registers Go reserves that user handlers must not
	// overwrite. R31 is absent because every reference to it is rejected.
	reservedWriteRegisters = map[string]string{
		"R1":  "stack pointer",
		"SP":  "stack pointer",
		"R2":  "TOC/SB pointer",
		"R13": "TLS pointer",
		"R30": "g (goroutine pointer)",
		"g":   "goroutine pointer (R30)",
		"LR":  "link register (return address)",
	}

	// nonWritingMnemonics lists instructions and directives that leave their last operand
	// unchanged.
	nonWritingMnemonics = mnemonicSet(
		asmppc64.OperationBranch,
		asmppc64.OperationBranchLink,
		asmppc64.OperationCall,
		asmppc64.OperationReturn,
		asmppc64.OperationBranchIfEqual,
		asmppc64.OperationBranchIfNotEqual,
		asmppc64.OperationBranchIfLess,
		asmppc64.OperationBranchIfLessOrEqual,
		asmppc64.OperationBranchIfGreater,
		asmppc64.OperationBranchIfGreaterOrEqual,
		asmppc64.OperationBranchIfOverflow,
		asmppc64.OperationBranchIfNoOverflow,
		asmppc64.OperationBranchConditional,
		asmppc64.OperationBranchDecrementNotZero,
		asmppc64.OperationTrapWord,
		asmppc64.OperationTrapDoubleword,
		asmppc64.DirectiveData,
		asmppc64.DirectiveGlobal,
		asmppc64.DirectiveWord,
		asmppc64.DirectiveDoubleWord,
		asmppc64.DirectiveProgramCounterAlign,
	)

	// updateMemoryOperations lists load/store-with-update instructions whose base is
	// modified and cannot be R0, a reserved register, or equal to the load target.
	updateMemoryOperations = mnemonicSet(
		asmppc64.OperationMove64BitsUpdate,
		asmppc64.OperationMoveSigned32BitsUpdate,
		asmppc64.OperationMoveUnsigned32BitsUpdate,
		asmppc64.OperationMoveSigned16BitsUpdate,
		asmppc64.OperationMoveUnsigned16BitsUpdate,
		asmppc64.OperationMoveSigned8BitsUpdate,
		asmppc64.OperationMoveUnsigned8BitsUpdate,
		asmppc64.OperationFloatMove64BitsUpdate,
		asmppc64.OperationFloatMove32BitsUpdate,
	)

	// byteReversedMemoryOperations lists zero-displacement or indexed byte-reversed
	// load/store instructions.
	byteReversedMemoryOperations = mnemonicSet(
		asmppc64.OperationMove64BitsByteReversed,
		asmppc64.OperationMove32BitsByteReversed,
		asmppc64.OperationMove16BitsByteReversed,
	)

	// separateRegisterVectorMemoryOperations lists POWER9 VSX loads/stores taking separate
	// Ra, Rb register operands instead of parenthesised (Ra)(Rb).
	separateRegisterVectorMemoryOperations = mnemonicSet(
		asmppc64.OperationVectorLoadIndexed,
		asmppc64.OperationVectorStoreIndexed,
		asmppc64.OperationVectorLoadLeft,
		asmppc64.OperationVectorStoreLeft,
		asmppc64.OperationVectorLoadLeftJustifiedWithLength,
		asmppc64.OperationVectorStoreLeftJustifiedWithLength,
	)

	// compareOperations lists scalar integer compare instructions (left vs right in Go
	// ppc64).
	compareOperations = mnemonicSet(
		asmppc64.OperationCompare64Bits,
		asmppc64.OperationCompareUnsigned64Bits,
		asmppc64.OperationCompare32Bits,
		asmppc64.OperationCompareUnsigned32Bits,
	)

	// immediateRanges lists instructions whose immediate operand Go's assembler truncates
	// silently, with the operand position and the range the encoding holds.
	immediateRanges = map[string]immediateRange{
		asmppc64.OperationShiftLeft64Bits:                        {operandIndex: 0, minimum: 0, maximum: 63},
		asmppc64.OperationShiftRightLogical64Bits:                {operandIndex: 0, minimum: 0, maximum: 63},
		asmppc64.OperationShiftRightArithmetic64Bits:             {operandIndex: 0, minimum: 0, maximum: 63},
		asmppc64.OperationShiftLeft64BitsSetCondition:            {operandIndex: 0, minimum: 0, maximum: 63},
		asmppc64.OperationShiftRightLogical64BitsSetCondition:    {operandIndex: 0, minimum: 0, maximum: 63},
		asmppc64.OperationShiftRightArithmetic64BitsSetCondition: {operandIndex: 0, minimum: 0, maximum: 63},
		asmppc64.OperationShiftLeft32Bits:                        {operandIndex: 0, minimum: 0, maximum: 31},
		asmppc64.OperationShiftRightLogical32Bits:                {operandIndex: 0, minimum: 0, maximum: 31},
		asmppc64.OperationShiftRightArithmetic32Bits:             {operandIndex: 0, minimum: 0, maximum: 31},
		asmppc64.OperationShiftLeft32BitsSetCondition:            {operandIndex: 0, minimum: 0, maximum: 31},
		asmppc64.OperationShiftRightLogical32BitsSetCondition:    {operandIndex: 0, minimum: 0, maximum: 31},
		asmppc64.OperationShiftRightArithmetic32BitsSetCondition: {operandIndex: 0, minimum: 0, maximum: 31},
		asmppc64.OperationVectorSplatImmediateByte:               {operandIndex: 0, minimum: -16, maximum: 15},
		asmppc64.OperationVectorSplatImmediateHalfword:           {operandIndex: 0, minimum: -16, maximum: 15},
		asmppc64.OperationVectorSplatImmediateWord:               {operandIndex: 0, minimum: -16, maximum: 15},
		asmppc64.OperationVectorShiftLeftDoubleOctetImmediate:    {operandIndex: 0, minimum: 0, maximum: 15},
		asmppc64.OperationVectorSplatByte:                        {operandIndex: 0, minimum: 0, maximum: 15},
		asmppc64.OperationVectorSplatHalfword:                    {operandIndex: 0, minimum: 0, maximum: 7},
		asmppc64.OperationVectorSplatWord:                        {operandIndex: 0, minimum: 0, maximum: 3},
		asmppc64.OperationVectorScalarSplatWord:                  {operandIndex: 1, minimum: 0, maximum: 3},
		asmppc64.OperationVectorScalarPermuteDoublewordImmediate: {operandIndex: 2, minimum: 0, maximum: 3},
		asmppc64.OperationVectorScalarShiftLeftDoubleImmediate:   {operandIndex: 2, minimum: 0, maximum: 3},
		asmppc64.OperationVectorScalarSplatImmediateByte:         {operandIndex: 0, minimum: 0, maximum: 255},
	}

	// wordRotateMaskOperations lists 32-bit rotate-and-mask instructions whose wrapping
	// literal masks leak into the upper 32 bits of a 64-bit register.
	wordRotateMaskOperations = mnemonicSet(
		asmppc64.OperationRotateLeftWordAndMask,
		asmppc64.OperationRotateLeftWordMaskInsert,
		asmppc64.OperationRotateLeftWordAndMaskSetCondition,
		asmppc64.OperationRotateLeftWordMaskInsertSetCondition,
	)

	// vectorScalarOnlyOperations lists VSX instructions that reject F* register spellings in
	// Go's assembler.
	vectorScalarOnlyOperations = map[string]struct{}{

		asmppc64.OperationVectorLoadDoubleword2X:                 {},
		asmppc64.OperationVectorStoreDoubleword2X:                {},
		asmppc64.OperationVectorLoadWord4X:                       {},
		asmppc64.OperationVectorStoreWord4X:                      {},
		asmppc64.OperationVectorLoadSplatDoublewordX:             {},
		asmppc64.OperationVectorLoad:                             {},
		asmppc64.OperationVectorStore:                            {},
		asmppc64.OperationVectorLoadIndexed:                      {},
		asmppc64.OperationVectorStoreIndexed:                     {},
		asmppc64.OperationVectorLoadLeft:                         {},
		asmppc64.OperationVectorStoreLeft:                        {},
		asmppc64.OperationVectorLoadByte16X:                      {},
		asmppc64.OperationVectorStoreByte16X:                     {},
		asmppc64.OperationVectorLoadPair:                         {},
		asmppc64.OperationVectorStorePair:                        {},
		asmppc64.OperationMoveToVectorScalarDoublewords:          {},
		asmppc64.OperationVectorScalarPermuteDoublewordImmediate: {},
		asmppc64.OperationVectorScalarSelect:                     {},
		asmppc64.OperationVectorScalarShiftLeftDoubleImmediate:   {},
		asmppc64.OperationVectorScalarSplatWord:                  {},
		asmppc64.OperationVectorScalarSplatImmediateWord:         {}}

	// vectorMultimediaOnlyOperations lists VMX instructions that accept only V0-V31 vector
	// registers.
	vectorMultimediaOnlyOperations = map[string]struct{}{

		asmppc64.OperationVectorPermute:                                   {},
		asmppc64.OperationVectorPermuteRight:                              {},
		asmppc64.OperationVectorPermuteExclusiveOr:                        {},
		asmppc64.OperationVectorSelect:                                    {},
		asmppc64.OperationVectorShiftLeftDoubleOctetImmediate:             {},
		asmppc64.OperationVectorAnd:                                       {},
		asmppc64.OperationVectorAndNot:                                    {},
		asmppc64.OperationVectorOr:                                        {},
		asmppc64.OperationVectorExclusiveOr:                               {},
		asmppc64.OperationVectorNor:                                       {},
		asmppc64.OperationVectorAddByte:                                   {},
		asmppc64.OperationVectorAddHalfword:                               {},
		asmppc64.OperationVectorAddWord:                                   {},
		asmppc64.OperationVectorAddDoubleword:                             {},
		asmppc64.OperationVectorSubtractByte:                              {},
		asmppc64.OperationVectorSubtractHalfword:                          {},
		asmppc64.OperationVectorSubtractWord:                              {},
		asmppc64.OperationVectorSubtractDoubleword:                        {},
		asmppc64.OperationVectorMultiplyLowWord:                           {},
		asmppc64.OperationVectorMultiplyLowDoubleword:                     {},
		asmppc64.OperationVectorCompareEqualByte:                          {},
		asmppc64.OperationVectorCompareEqualByteSetCR:                     {},
		asmppc64.OperationVectorCompareEqualHalfword:                      {},
		asmppc64.OperationVectorCompareEqualWord:                          {},
		asmppc64.OperationVectorCompareEqualDoubleword:                    {},
		asmppc64.OperationVectorCompareGreaterUnsignedByte:                {},
		asmppc64.OperationVectorCompareGreaterSignedByte:                  {},
		asmppc64.OperationVectorCompareGreaterUnsignedWord:                {},
		asmppc64.OperationVectorCompareGreaterSignedWord:                  {},
		asmppc64.OperationVectorCompareGreaterUnsignedDoubleword:          {},
		asmppc64.OperationVectorCompareGreaterSignedDoubleword:            {},
		asmppc64.OperationVectorShiftLeftByte:                             {},
		asmppc64.OperationVectorShiftRightByte:                            {},
		asmppc64.OperationVectorShiftLeftWord:                             {},
		asmppc64.OperationVectorShiftRightWord:                            {},
		asmppc64.OperationVectorShiftLeftDoubleword:                       {},
		asmppc64.OperationVectorShiftRightDoubleword:                      {},
		asmppc64.OperationVectorSplatImmediateByte:                        {},
		asmppc64.OperationVectorSplatImmediateHalfword:                    {},
		asmppc64.OperationVectorSplatImmediateWord:                        {},
		asmppc64.OperationVectorSplatByte:                                 {},
		asmppc64.OperationVectorSplatHalfword:                             {},
		asmppc64.OperationVectorSplatWord:                                 {},
		asmppc64.OperationVectorBitPermuteQuadword:                        {},
		asmppc64.OperationVectorPopulationCountByte:                       {},
		asmppc64.OperationVectorPopulationCountDoubleword:                 {},
		asmppc64.OperationVectorCountLeadingZerosByte:                     {},
		asmppc64.OperationVectorCountLeadingZerosDoubleword:               {},
		asmppc64.OperationVectorCountLeadingZeroLeastSignificantBitsByte:  {},
		asmppc64.OperationVectorCountTrailingZeroLeastSignificantBitsByte: {},
		asmppc64.OperationVectorMergeEvenWord:                             {},
		asmppc64.OperationVectorMergeOddWord:                              {}}

	// validPCAlignValues lists the numeric PCALIGN values accepted by Go's ppc64 assembler.
	validPCAlignValues = map[int64]struct{}{
		8: {}, 16: {}, 32: {}, 64: {},
	}

	// storeMnemonics lists instructions whose last operand is a memory destination rather
	// than a written register.
	storeMnemonics = mnemonicSet(
		asmppc64.OperationVectorStoreDoubleword2X,
		asmppc64.OperationVectorStoreWord4X,
		asmppc64.OperationVectorStore,
		asmppc64.OperationVectorStoreIndexed,
		asmppc64.OperationVectorStoreLeft,
		asmppc64.OperationVectorStoreLeftJustifiedWithLength,
		asmppc64.OperationVectorStoreByte16X,
		asmppc64.OperationVectorStoreHalfword8X,
		asmppc64.OperationVectorStorePair,
	)

	// quadwordAlignedOperations lists DQ-form instructions requiring 16-byte-aligned
	// displacements.
	quadwordAlignedOperations = mnemonicSet(
		asmppc64.OperationVectorLoad,
		asmppc64.OperationVectorStore,
		asmppc64.OperationVectorLoadPair,
		asmppc64.OperationVectorStorePair,
	)

	// stackAdjustOperations lists the instructions that may adjust R1 by a constant.
	stackAdjustOperations = mnemonicSet(
		asmppc64.OperationAdd,
		asmppc64.OperationSubtract,
	)
)

// immediateRange is the operand position and inclusive range of an immediate that Go's
// ppc64 assembler would otherwise truncate.
type immediateRange struct {
	// operandIndex is the position of the immediate operand.
	operandIndex int

	// minimum is the lowest value the encoding holds.
	minimum int64

	// maximum is the highest value the encoding holds.
	maximum int64
}

// ppc64Validator walks a parsed ppc64 handler body and collects problems.
type ppc64Validator struct {
	// file is the asmast syntax tree for the handler body.
	file *ast.File

	// architecture identifies ppc64le, ppc64 or ppc64x.
	architecture asmgen.Architecture

	// problems holds every validation problem found, in source order.
	problems bodyast.Problems

	// isa is the configured Power ISA floor.
	isa ISALevel
}

// checkStatement dispatches one parsed statement to all applicable static checks.
//
// Takes line (int) which is the one-based line number inside the handler body.
// Takes statement (ast.Statement) which is a statement from the handler body.
func (v *ppc64Validator) checkStatement(line int, statement ast.Statement) {
	switch typed := statement.(type) {
	case *ast.Data:
		v.checkDataEndian(line, typed)
	case *ast.Pcalign:
		v.checkPCAlign(line, typed.Alignment)
	case *ast.BadStatement:
		if typed.Mnemonic == asmppc64.DirectiveProgramCounterAlign {
			v.problems.Report(line, "PCALIGN requires one immediate operand ($8, $16, $32 or $64)")
		}
	case *ast.Instruction:
		v.checkInstruction(line, typed)
	default:
	}
}

// checkInstruction runs all applicable checks on one parsed instruction.
//
// Takes line (int) which is the one-based line number inside the handler body.
// Takes instruction (*ast.Instruction) which is the parsed instruction node.
func (v *ppc64Validator) checkInstruction(line int, instruction *ast.Instruction) {
	mnemonic := instruction.Mnemonic
	if replacement, found := forbiddenMnemonics[mnemonic]; found {
		v.problems.Report(line, "%s is not a Go ppc64 mnemonic; use %s", mnemonic, replacement)
		return
	}
	v.checkISAAndEndian(line, mnemonic)
	v.checkRegisters(line, mnemonic, instruction.Operands)
	v.checkMemoryAndAlignment(line, mnemonic, instruction.Operands)
	v.checkRotatesShiftsAndCompares(line, mnemonic, instruction.Operands)
	v.checkVectorBanks(line, mnemonic, instruction.Operands)
}

// checkDataEndian rejects multi-byte DATA constants inside shared ppc64x bodies, while
// allowing address entries such as $symbol(SB), which the linker writes in target order.
//
// Takes line (int) which is the one-based line number.
// Takes data (*ast.Data) which is the parsed DATA statement.
func (v *ppc64Validator) checkDataEndian(line int, data *ast.Data) {
	if v.architecture != asmgen.ArchitecturePPC64X || data.Target == nil {
		return
	}
	if address, isMemory := data.Value.(*ast.Memory); isMemory && address.Prefix == constantPrefix {
		return
	}
	switch data.Target.Size {
	case dataSizeHalfword, dataSizeWord, dataSizeDoubleword:
		v.problems.Report(line, "DATA multi-byte value %s in shared ppc64x is endian-dependent; use NewLittleEndian and NewBigEndian with Emitter.DataBytes",
			v.file.Text(data.Target))
	default:
	}
}

// checkISAAndEndian checks ISA-floor gating and endian-specific hazards.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction or directive name.
func (v *ppc64Validator) checkISAAndEndian(line int, mnemonic string) {
	if required := requiredISA(mnemonic); required > v.isa {
		v.problems.Report(line, "%s requires %s or higher (configured %s)", mnemonic, required, v.isa)
	}
	if mnemonic == asmppc64.OperationVectorPermuteRight && v.architecture == asmgen.ArchitecturePPC64 {
		v.problems.Report(line, "VPERMR uses right-indexed little-endian numbering; use VPERM on big-endian ppc64")
	}
	if v.architecture == asmgen.ArchitecturePPC64X && mnemonic == asmppc64.DirectiveDoubleWord {
		v.problems.Report(line, "DWORD in shared ppc64x is endian-dependent; split into NewLittleEndian and NewBigEndian")
	}
}

// checkRegisters checks R0, R31 and reserved register hazards on one instruction.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkRegisters(line int, mnemonic string, operands []ast.Operand) {
	if bodyast.OperandsReferenceRegister(v.file, operands, registerTempName) {
		v.problems.Report(line, "R31 (REGTMP) is reserved for Go's ppc64 assembler and must not be read or written")
	}
	destination, hasDestination := destinationRegister(v.file, mnemonic, operands)
	if !hasDestination {
		return
	}
	if role, reserved := reservedWriteRegisters[destination]; reserved && !isAllowedStackAdjust(v.file, mnemonic, operands, destination) {
		v.problems.Report(line, "writing %s clobbers %s", destination, role)
	}
	if destination == zeroIndexRegister && !isAllowedR0Zeroing(v.file, mnemonic, operands) {
		v.problems.Report(line, "writing R0 violates Go's ppc64 zero-register invariant (only MOVD $0, R0 or XOR/OR zeroing is allowed)")
	}
}

// checkMemoryAndAlignment checks R0 base hazards, update forms and alignment.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkMemoryAndAlignment(line int, mnemonic string, operands []ast.Operand) {
	if _, isSeparateRegister := separateRegisterVectorMemoryOperations[mnemonic]; isSeparateRegister {
		v.checkSeparateRegisterVectorMemory(line, mnemonic, operands)
		return
	}
	if _, isByteReversed := byteReversedMemoryOperations[mnemonic]; isByteReversed {
		v.checkByteReversedMemory(line, mnemonic, operands)
		return
	}
	for index, operand := range operands {
		v.checkMemoryOperand(line, mnemonic, operands, index, operand)
	}
}

// checkPCAlign checks that PCALIGN has an immediate alignment in {$8, $16, $32, $64}.
//
// Takes line (int) which is the one-based line number.
// Takes alignment (ast.Operand) which is the parsed alignment operand.
func (v *ppc64Validator) checkPCAlign(line int, alignment ast.Operand) {
	value, ok := bodyast.ImmediateInt64(alignment)
	if !ok {
		v.problems.Report(line, "PCALIGN %s is unsupported on ppc64; use $8, $16, $32 or $64", v.file.Text(alignment))
		return
	}
	if _, valid := validPCAlignValues[value]; !valid {
		v.problems.Report(line, "PCALIGN %s is unsupported on ppc64; use $8, $16, $32 or $64", v.file.Text(alignment))
	}
}

// checkSeparateRegisterVectorMemory checks LXVX/STXVX/LXVL/STXVL/LXVLL/STXVLL syntax and
// R0 base hazards on the length-controlled forms.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is a separate-register VSX load or store.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkSeparateRegisterVectorMemory(line int, mnemonic string, operands []ast.Operand) {
	for _, operand := range operands {
		if _, isMemory := operand.(*ast.Memory); isMemory {
			v.problems.Report(line, "%s takes separate register operands (such as LXVX Rbase, Rindex, Xt), not %s",
				mnemonic, v.file.Text(operand))
			return
		}
	}
	if len(operands) != threeOperands {
		return
	}
	switch mnemonic {
	case asmppc64.OperationVectorLoadLeft, asmppc64.OperationVectorLoadLeftJustifiedWithLength:
		if bodyast.RegisterName(operands[0]) == zeroIndexRegister {
			v.problems.Report(line, "%s cannot use R0 as base address register", mnemonic)
		}
	case asmppc64.OperationVectorStoreLeft, asmppc64.OperationVectorStoreLeftJustifiedWithLength:
		if bodyast.RegisterName(operands[1]) == zeroIndexRegister {
			v.problems.Report(line, "%s cannot use R0 as base address register", mnemonic)
		}
	default:
	}
}

// checkByteReversedMemory verifies that MOVDBR/MOVWBR/MOVHBR use zero-displacement
// (Rbase), indexed (Ra)(Rb) or (Ra+Rb) operands without a non-zero offset.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is MOVDBR, MOVWBR or MOVHBR.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkByteReversedMemory(line int, mnemonic string, operands []ast.Operand) {
	hasMemory := false
	for _, operand := range operands {
		memory, ok := operand.(*ast.Memory)
		if !ok {
			continue
		}
		hasMemory = true
		if !v.checkByteReversedMemoryOperand(line, mnemonic, operand, memory) {
			return
		}
	}
	if !hasMemory {
		v.problems.Report(line, "%s requires an indexed or zero-displacement memory operand (such as (R3)(R0))", mnemonic)
	}
}

// checkByteReversedMemoryOperand validates a single memory operand of MOVDBR, MOVWBR or
// MOVHBR.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is MOVDBR, MOVWBR or MOVHBR.
// Takes operand (ast.Operand) which is the operand node.
// Takes memory (*ast.Memory) which is the parsed memory operand.
//
// Returns bool which is false when validation should stop checking further operands.
func (v *ppc64Validator) checkByteReversedMemoryOperand(line int, mnemonic string, operand ast.Operand, memory *ast.Memory) bool {
	if memory.Base != nil && memory.Index != nil {
		if memory.Base.Name == zeroIndexRegister && memory.Index.Name != zeroIndexRegister {
			v.problems.Report(line, "%s %s puts R0 first; write (%s)(R0)", mnemonic, v.file.Text(operand), memory.Index.Name)
		}
		return true
	}
	if memory.Base == nil || memory.OffsetValue != 0 {
		v.problems.Report(line, "%s requires a zero-displacement or indexed memory operand (such as (R3) or (R3)(R0)), got %s",
			mnemonic, v.file.Text(operand))
		return false
	}
	if memory.Base.Name == zeroIndexRegister {
		v.problems.Report(line, "%s memory operand %s uses R0 as base", mnemonic, v.file.Text(operand))
	}
	return true
}

// checkMemoryOperand inspects one memory operand for R0 base, update-form and alignment
// traps.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are all operands on the instruction.
// Takes index (int) which is the operand position.
// Takes operand (ast.Operand) which is the candidate operand node.
func (v *ppc64Validator) checkMemoryOperand(
	line int,
	mnemonic string,
	operands []ast.Operand,
	index int,
	operand ast.Operand,
) {
	memory, ok := operand.(*ast.Memory)
	if !ok || memory.Prefix == constantPrefix || memory.Base == nil {
		return
	}
	if memory.Index != nil {
		v.checkIndexedMemory(line, mnemonic, operands, index, operand, memory.Base.Name, memory.Index.Name)
		return
	}
	if memory.Base.Name == zeroIndexRegister {
		v.problems.Report(line, "memory operand %s uses R0 as base (hardware treats R0 as literal zero)", v.file.Text(operand))
	}
	v.checkUpdateAndAlignment(line, mnemonic, operands, index, memory.OffsetValue, memory.Base.Name)
}

// checkIndexedMemory validates R0 placement and indexed update-form hazards.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are all operands on the instruction.
// Takes index (int) which is the memory operand position.
// Takes operand (ast.Operand) which is the indexed memory node.
// Takes base (string) which is the base register name.
// Takes indexRegister (string) which is the index register name.
func (v *ppc64Validator) checkIndexedMemory(
	line int,
	mnemonic string,
	operands []ast.Operand,
	index int,
	operand ast.Operand,
	base string,
	indexRegister string,
) {
	if base == zeroIndexRegister && indexRegister != zeroIndexRegister {
		v.problems.Report(line, "indexed operand %s puts R0 as base; write (%s)(R0)", v.file.Text(operand), indexRegister)
	}
	if _, isUpdate := updateMemoryOperations[mnemonic]; !isUpdate {
		return
	}
	if indexRegister == zeroIndexRegister {
		v.problems.Report(line, "%s indexed update form cannot update R0 in %s", mnemonic, v.file.Text(operand))
	}
	v.checkUpdatedBaseRegister(line, mnemonic, operands, index, indexRegister)
}

// checkUpdateAndAlignment validates update-form base rules and DS/DQ displacement
// multiples.
//
// Below POWER10, Go splits a DS-form displacement outside 16 bits into ADDIS and a
// DS-form load whose low two displacement bits overwrite the extended opcode, so every
// such displacement must be a multiple of 4. POWER10 uses prefixed loads and stores for
// those displacements instead.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are all operands on the instruction.
// Takes index (int) which is the memory operand index.
// Takes displacement (int64) which is the evaluated displacement offset.
// Takes base (string) which is the base register name.
func (v *ppc64Validator) checkUpdateAndAlignment(
	line int,
	mnemonic string,
	operands []ast.Operand,
	index int,
	displacement int64,
	base string,
) {
	if _, isUpdate := updateMemoryOperations[mnemonic]; isUpdate {
		if mnemonic == asmppc64.OperationMoveSigned32BitsUpdate && index == 0 {
			v.problems.Report(line, "MOVWU has no D-form load instruction on ppc64; use MOVWZU or MOVW")
		}
		v.checkUpdatedBaseRegister(line, mnemonic, operands, index, base)
	}
	if !isGeneralRegister(base) {
		return
	}
	fitsDSForm := displacement >= dsFormMinimumDisplacement && displacement <= dsFormMaximumDisplacement
	if isDSFormMemoryOperation(mnemonic, index) && displacement%dsFormAlignment != 0 && (fitsDSForm || v.isa < ISAPower10) {
		v.problems.Report(line, "%s displacement %d is not a multiple of 4 (DS-form requirement)", mnemonic, displacement)
	}
	if _, isQuadword := quadwordAlignedOperations[mnemonic]; isQuadword && displacement%dqFormAlignment != 0 {
		v.problems.Report(line, "%s displacement %d must be a multiple of 16 (DQ-form)", mnemonic, displacement)
	}
}

// checkUpdatedBaseRegister validates that an update-form load/store does not clobber a
// reserved register or alias its load target.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the update-form instruction.
// Takes operands ([]ast.Operand) which are all operands on the instruction.
// Takes memoryOperandIndex (int) which is 0 for loads and 1 for stores.
// Takes updatedBase (string) which is the register modified by the update.
func (v *ppc64Validator) checkUpdatedBaseRegister(
	line int,
	mnemonic string,
	operands []ast.Operand,
	memoryOperandIndex int,
	updatedBase string,
) {
	if memoryOperandIndex == 0 && len(operands) == twoOperands && updatedBase == bodyast.RegisterName(operands[1]) {
		v.problems.Report(line, "%s cannot use the same register %s as both updated base and load target", mnemonic, updatedBase)
	}
	if role, reserved := reservedWriteRegisters[updatedBase]; reserved {
		v.problems.Report(line, "%s updates reserved register %s (%s)", mnemonic, updatedBase, role)
	}
}

// checkRotatesShiftsAndCompares validates RLDCL, RLWNM/RLWMI masks, immediate ranges and
// compare operand order.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkRotatesShiftsAndCompares(line int, mnemonic string, operands []ast.Operand) {
	switch {
	case mnemonic == asmppc64.OperationRotateLeftDoublewordClearLeftSetCondition:
		v.problems.Report(line, "%s is encoded by Go's assembler as RLDICLCC with the shift register number as an immediate; use RLDCL followed by CMP", mnemonic)
	case mnemonic == asmppc64.OperationRotateLeftDoublewordClearLeft && len(operands) > 0 && bodyast.IsImmediate(operands[0]):
		v.problems.Report(line, "%s with immediate shift %s hits a Go assembler bug; use RLDICL", mnemonic, v.file.Text(operands[0]))
	default:
	}
	if _, isWordRotate := wordRotateMaskOperations[mnemonic]; isWordRotate {
		v.checkWordRotateMask(line, mnemonic, operands)
	}
	if bounds, hasRange := immediateRanges[mnemonic]; hasRange && bounds.operandIndex < len(operands) {
		v.checkImmediateRange(line, mnemonic, operands[bounds.operandIndex], bounds)
	}
	if _, isCompare := compareOperations[mnemonic]; isCompare && len(operands) >= twoOperands &&
		bodyast.IsImmediate(operands[0]) {
		leftText := v.file.Text(operands[0])
		rightText := v.file.Text(operands[1])
		v.problems.Report(line, "%s compares left against right (write %s %s, %s instead of %s %s, %s)",
			mnemonic, mnemonic, rightText, leftText, mnemonic, leftText, rightText)
	}
}

// checkWordRotateMask rejects literal wrapping masks on RLWNM and RLWMI that leak upper
// 32 bits in 64-bit registers while allowing non-wrapping masks such as $0xffffffff.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is RLWNM, RLWMI, RLWNMCC or RLWMICC.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkWordRotateMask(line int, mnemonic string, operands []ast.Operand) {
	if len(operands) == fourOperands {
		rawMask, ok := bodyast.ImmediateUint64(operands[2])
		if ok {
			mask := uint32(rawMask & uint64(fullMask32))
			if mask != fullMask32 && mask&wrapMaskEndpoints == wrapMaskEndpoints {
				v.problems.Report(line, "%s wrapping literal mask %s sets bits in the upper 32 bits of the 64-bit destination",
					mnemonic, v.file.Text(operands[2]))
			}
		}
		return
	}
	if len(operands) == fiveOperands {
		maskBegin, beginOK := bodyast.ImmediateInt64(operands[2])
		maskEnd, endOK := bodyast.ImmediateInt64(operands[3])
		if beginOK && endOK && maskBegin > maskEnd {
			v.problems.Report(line, "%s wrapping mask mb=%d > me=%d sets bits in the upper 32 bits of the 64-bit destination",
				mnemonic, maskBegin, maskEnd)
		}
	}
}

// checkImmediateRange rejects an immediate operand outside the range its encoding holds,
// which Go's assembler would otherwise truncate silently.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operand (ast.Operand) which is the immediate operand.
// Takes bounds (immediateRange) which is the inclusive range the encoding holds.
func (v *ppc64Validator) checkImmediateRange(line int, mnemonic string, operand ast.Operand, bounds immediateRange) {
	value, ok := bodyast.ImmediateInt64(operand)
	if !ok {
		return
	}
	if value < bounds.minimum || value > bounds.maximum {
		v.problems.Report(line, "%s immediate %d is out of range [%d, %d]", mnemonic, value, bounds.minimum, bounds.maximum)
	}
}

// checkVectorBanks checks VSX-only, VMX-only, F*/V* bank mixing and LXVP/STXVP pair
// rules.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkVectorBanks(line int, mnemonic string, operands []ast.Operand) {
	hasFloatingPoint, hasVector := classifyVectorOperands(operands)
	if hasFloatingPoint && hasVector {
		v.problems.Report(line, "%s mixes F* and V*/VS* registers in one instruction; use VS* consistently", mnemonic)
	}
	if _, isVectorScalarOnly := vectorScalarOnlyOperations[mnemonic]; isVectorScalarOnly && hasFloatingPoint {
		v.problems.Report(line, "%s rejects F* registers in Go's ppc64 assembler; use VS* or V*", mnemonic)
	}
	if _, isVectorMultimediaOnly := vectorMultimediaOnlyOperations[mnemonic]; isVectorMultimediaOnly {
		v.checkVMXOnlyOperands(line, mnemonic, operands)
	}
	if mnemonic == asmppc64.OperationVectorLoadPair || mnemonic == asmppc64.OperationVectorStorePair {
		v.checkPairRegister(line, mnemonic, operands)
	}
}

// checkVMXOnlyOperands verifies that a VMX-only instruction uses only V0-V31 vector
// operands.
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is the VMX instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkVMXOnlyOperands(line int, mnemonic string, operands []ast.Operand) {
	for _, operand := range operands {
		name := bodyast.RegisterName(operand)
		if isVSXRegister(name) || isFloatingPointRegister(name) {
			v.problems.Report(line, "%s is a VMX instruction and accepts only V0-V31, not %s", mnemonic, name)
			return
		}
	}
}

// checkPairRegister verifies that LXVP and STXVP use an even-numbered VS0-VS62 pair (Go's
// assembler rejects V* and F* spellings on LXVP/STXVP).
//
// Takes line (int) which is the one-based line number.
// Takes mnemonic (string) which is LXVP or STXVP.
// Takes operands ([]ast.Operand) which are the parsed operands.
func (v *ppc64Validator) checkPairRegister(line int, mnemonic string, operands []ast.Operand) {
	for _, operand := range operands {
		name := bodyast.RegisterName(operand)
		if isVMXRegister(name) {
			v.problems.Report(line, "%s requires even VS0-VS62 spelling (Go rejects V* register %s)", mnemonic, name)
			continue
		}
		if !isVSXRegister(name) {
			continue
		}
		index, err := parseVectorScalarRegister(name)
		if err == nil && index%vectorPairStride != 0 {
			v.problems.Report(line, "%s requires an even-numbered VSX register pair, got %s", mnemonic, name)
		}
	}
}

// validateBody checks the emitted handler body for instruction and register errors.
//
// Excess problems are counted in a final summary.
//
// Takes body (string) which is the handler text after its TEXT directive.
// Takes architecture (asmgen.Architecture) which selects ppc64le, ppc64 or ppc64x.
// Takes isa (ISALevel) which is the minimum Power ISA generation.
//
// Returns error which wraps asmgen.ErrHandlerValidation for body problems or
// asmgen.ErrCancelled and the context's cause on cancellation.
func validateBody(ctx context.Context, body string, architecture asmgen.Architecture, isa ISALevel) error {
	goarch := "ppc64le"
	if architecture == asmgen.ArchitecturePPC64 {
		goarch = "ppc64"
	}
	file, err := bodyast.Parse(ctx, goarch, body)
	if err != nil {
		return err
	}
	walker := &ppc64Validator{
		file:         file,
		architecture: architecture,
		problems:     bodyast.Problems{},
		isa:          isa,
	}
	if err := bodyast.EachStatement(ctx, file, walker.checkStatement); err != nil {
		return err
	}
	return walker.problems.Err()
}

// isZeroImmediate reports whether operand is an immediate constant equal to zero.
//
// Takes operand (ast.Operand) which is the candidate operand.
//
// Returns bool which is true for $0 (including constant expressions evaluating to zero).
func isZeroImmediate(operand ast.Operand) bool {
	immediate, ok := operand.(*ast.Immediate)
	return ok && immediate.Prefix == constantPrefix && immediate.Value == 0
}

// destinationRegister returns the general, link or reserved register written by an
// instruction, if any.
//
// Takes file (*ast.File) which supplies the token stream for bad operands.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
//
// Returns string which is the written register name.
// Returns bool which is false for stores, branches, compares, traps and directives.
func destinationRegister(file *ast.File, mnemonic string, operands []ast.Operand) (string, bool) {
	if len(operands) == 0 {
		return "", false
	}
	if _, isCompare := compareOperations[mnemonic]; isCompare {
		return "", false
	}
	if _, isStore := storeMnemonics[mnemonic]; isStore {
		return "", false
	}
	if _, nonWriting := nonWritingMnemonics[mnemonic]; nonWriting {
		return "", false
	}
	last := bodyast.BareName(file, operands[len(operands)-1])
	if _, reserved := reservedWriteRegisters[last]; reserved || isGeneralRegister(last) || last == stackPointerAlias || last == goroutineRegisterAlias {
		return last, true
	}
	return "", false
}

// isAllowedStackAdjust reports whether an instruction performs a constant stack pointer
// adjustment on R1 or SP.
//
// Takes file (*ast.File) which supplies the token stream for bad operands.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
// Takes destination (string) which is the written register name.
//
// Returns bool which is true for ADD or SUB $imm, R1/SP[, R1/SP].
func isAllowedStackAdjust(file *ast.File, mnemonic string, operands []ast.Operand, destination string) bool {
	if destination != stackPointerRegister && destination != stackPointerAlias {
		return false
	}
	if _, adjusts := stackAdjustOperations[mnemonic]; !adjusts || len(operands) < twoOperands || !bodyast.IsImmediate(operands[0]) {
		return false
	}
	if len(operands) == twoOperands {
		return true
	}
	middle := bodyast.BareName(file, operands[1])
	return len(operands) == threeOperands && (middle == stackPointerRegister || middle == stackPointerAlias)
}

// isAllowedR0Zeroing reports whether an instruction explicitly zeroes R0.
//
// Takes file (*ast.File) which supplies the token stream for bad operands.
// Takes mnemonic (string) which is the instruction name.
// Takes operands ([]ast.Operand) which are the parsed operands.
//
// Returns bool which is true for MOVD $0, R0, XOR R0, R0, R0, XOR R0, R0 or OR $0, R0,
// R0.
func isAllowedR0Zeroing(file *ast.File, mnemonic string, operands []ast.Operand) bool {
	if mnemonic == asmppc64.OperationMove64Bits && len(operands) == twoOperands &&
		isZeroImmediate(operands[0]) && bodyast.BareName(file, operands[1]) == zeroIndexRegister {
		return true
	}
	if mnemonic == asmppc64.OperationExclusiveOr {
		if len(operands) == twoOperands && bodyast.BareName(file, operands[0]) == zeroIndexRegister && bodyast.BareName(file, operands[1]) == zeroIndexRegister {
			return true
		}
		if len(operands) == threeOperands && bodyast.BareName(file, operands[0]) == zeroIndexRegister &&
			bodyast.BareName(file, operands[1]) == zeroIndexRegister && bodyast.BareName(file, operands[2]) == zeroIndexRegister {
			return true
		}
	}
	if mnemonic == asmppc64.OperationOr && len(operands) == threeOperands &&
		isZeroImmediate(operands[0]) && bodyast.BareName(file, operands[1]) == zeroIndexRegister && bodyast.BareName(file, operands[2]) == zeroIndexRegister {
		return true
	}
	return false
}

// isDSFormMemoryOperation reports whether the instruction and operand position encode a
// PowerPC DS-form memory instruction requiring a 4-byte-aligned displacement.
//
// Takes mnemonic (string) which is the instruction name.
// Takes operandIndex (int) which is 0 for loads and 1 for stores.
//
// Returns bool which is true for MOVD, MOVDU and MOVW loads (lwa).
func isDSFormMemoryOperation(mnemonic string, operandIndex int) bool {
	if mnemonic == asmppc64.OperationMove64Bits || mnemonic == asmppc64.OperationMove64BitsUpdate {
		return true
	}
	return mnemonic == asmppc64.OperationMoveSigned32Bits && operandIndex == 0
}

// classifyVectorOperands reports whether operands contain F* and/or V*/VS* registers.
//
// Takes operands ([]ast.Operand) which are the parsed instruction operands.
//
// Returns hasFloatingPoint (bool) which is true when any operand is F0-F31.
// Returns hasVector (bool) which is true when any operand is V0-V31 or VS0-VS63.
func classifyVectorOperands(operands []ast.Operand) (hasFloatingPoint bool, hasVector bool) {
	for _, operand := range operands {
		name := bodyast.RegisterName(operand)
		if isFloatingPointRegister(name) {
			hasFloatingPoint = true
		}
		if isVMXRegister(name) || isVSXRegister(name) {
			hasVector = true
		}
	}
	return hasFloatingPoint, hasVector
}
