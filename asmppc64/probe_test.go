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

package asmppc64

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen/internal/asmprobe"
)

type probeInstruction struct {
	mnemonic string
	operands string
}

func TestAllMnemonicsAssemble(t *testing.T) {
	t.Parallel()

	power8Probes := power8ProbeInstructions()
	power9Probes := power9ProbeInstructions()
	power10Probes := power10ProbeInstructions()

	probed := map[string]bool{
		DirectiveData:   true,
		DirectiveGlobal: true,
		OperationReturn: true,
	}
	for _, list := range [][]probeInstruction{power8Probes, power9Probes, power10Probes} {
		for _, probe := range list {
			probed[probe.mnemonic] = true
		}
	}
	assertAllMnemonicsProbed(t, probed)

	for _, goarch := range []string{"ppc64le", "ppc64"} {
		t.Run(goarch+"_power8", func(t *testing.T) {
			t.Parallel()
			assembleProbe(t, goarch, "power8", power8Probes)
		})
		t.Run(goarch+"_power9", func(t *testing.T) {
			t.Parallel()
			assembleProbe(t, goarch, "power9", power9Probes)
		})
		t.Run(goarch+"_power10", func(t *testing.T) {
			t.Parallel()
			assembleProbe(t, goarch, "power10", power10Probes)
		})
	}
}

func power8ProbeInstructions() []probeInstruction {
	return []probeInstruction{
		{mnemonic: DirectiveProgramCounterAlign, operands: "$16"},
		{mnemonic: DirectiveWord, operands: "$0x60000000"},
		{mnemonic: DirectiveDoubleWord, operands: "$0x6000000060000000"},
		{mnemonic: OperationMove64Bits, operands: "R3, R4"},
		{mnemonic: OperationMove64BitsUpdate, operands: "8(R3), R4"},
		{mnemonic: OperationMoveSigned32Bits, operands: "(R3), R4"},
		{mnemonic: OperationMoveUnsigned32Bits, operands: "(R3), R4"},
		{mnemonic: OperationMoveSigned32BitsUpdate, operands: "R4, 4(R3)"},
		{mnemonic: OperationMoveUnsigned32BitsUpdate, operands: "4(R3), R4"},
		{mnemonic: OperationMoveSigned16Bits, operands: "(R3), R4"},
		{mnemonic: OperationMoveUnsigned16Bits, operands: "(R3), R4"},
		{mnemonic: OperationMoveSigned16BitsUpdate, operands: "2(R3), R4"},
		{mnemonic: OperationMoveUnsigned16BitsUpdate, operands: "2(R3), R4"},
		{mnemonic: OperationMoveSigned8Bits, operands: "(R3), R4"},
		{mnemonic: OperationMoveUnsigned8Bits, operands: "(R3), R4"},
		{mnemonic: OperationMoveSigned8BitsUpdate, operands: "1(R3), R4"},
		{mnemonic: OperationMoveUnsigned8BitsUpdate, operands: "1(R3), R4"},
		{mnemonic: OperationMove64BitsByteReversed, operands: "(R3)(R0), R4"},
		{mnemonic: OperationMove32BitsByteReversed, operands: "(R3)(R0), R4"},
		{mnemonic: OperationMove16BitsByteReversed, operands: "(R3)(R0), R4"},
		{mnemonic: OperationFloatMove64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMove32Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMove64BitsUpdate, operands: "8(R3), F1"},
		{mnemonic: OperationFloatMove32BitsUpdate, operands: "4(R3), F1"},
		{mnemonic: OperationAdd, operands: "R3, R4, R5"},
		{mnemonic: OperationAddImmediateShifted, operands: "$1, R3, R4"},
		{mnemonic: OperationAddCarry, operands: "R3, R4, R5"},
		{mnemonic: OperationAddExtended, operands: "R3, R4, R5"},
		{mnemonic: OperationAddZeroExtended, operands: "R3, R4"},
		{mnemonic: OperationSubtract, operands: "R3, R4, R5"},
		{mnemonic: OperationSubtractCarry, operands: "R3, R4, R5"},
		{mnemonic: OperationSubtractExtended, operands: "R3, R4, R5"},
		{mnemonic: OperationNegate, operands: "R3, R4"},
		{mnemonic: OperationMultiplyLow64Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationMultiplyLow32Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationMultiplyHighSigned64Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationMultiplyHighUnsigned64Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationDivideSigned64Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationDivideUnsigned64Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationDivideSigned32Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationDivideUnsigned32Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationAnd, operands: "R3, R4, R5"},
		{mnemonic: OperationAndSetCondition, operands: "$1, R3, R4"},
		{mnemonic: OperationAndImmediateShifted, operands: "$1, R3, R4"},
		{mnemonic: OperationAndNot, operands: "R3, R4, R5"},
		{mnemonic: OperationOr, operands: "R3, R4, R5"},
		{mnemonic: OperationOrImmediateShifted, operands: "$1, R3, R4"},
		{mnemonic: OperationOrNot, operands: "R3, R4, R5"},
		{mnemonic: OperationExclusiveOr, operands: "R3, R4, R5"},
		{mnemonic: OperationExclusiveOrImmediateShifted, operands: "$1, R3, R4"},
		{mnemonic: OperationNor, operands: "R3, R4, R5"},
		{mnemonic: OperationEquivalence, operands: "R3, R4, R5"},
		{mnemonic: OperationShiftLeft64Bits, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftRightLogical64Bits, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftRightArithmetic64Bits, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftLeft32Bits, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftRightLogical32Bits, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftRightArithmetic32Bits, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftLeft64BitsSetCondition, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftRightLogical64BitsSetCondition, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftRightArithmetic64BitsSetCondition, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftLeft32BitsSetCondition, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftRightLogical32BitsSetCondition, operands: "$3, R3, R4"},
		{mnemonic: OperationShiftRightArithmetic32BitsSetCondition, operands: "$3, R3, R4"},
		{mnemonic: OperationRotateLeftDoublewordClearLeftSetCondition, operands: "R3, R4, $0xff, R5"},
		{mnemonic: OperationRotateLeftWordAndMaskSetCondition, operands: "$4, R3, $0x0000ffff, R4"},
		{mnemonic: OperationRotateLeftWordMaskInsertSetCondition, operands: "$4, R3, $0x0000ffff, R4"},
		{mnemonic: OperationRotateLeftDoublewordClearLeft, operands: "R3, R4, $0xff, R5"},
		{mnemonic: OperationRotateLeftDoublewordClearRight, operands: "R3, R4, $0xffffffffffffff00, R5"},
		{mnemonic: OperationRotateLeftDoublewordImmediateClearLeft, operands: "$8, R3, $56, R4"},
		{mnemonic: OperationRotateLeftDoublewordImmediateClearRight, operands: "$8, R3, $55, R4"},
		{mnemonic: OperationRotateLeftDoublewordImmediateClear, operands: "$8, R3, $48, R4"},
		{mnemonic: OperationRotateLeftDoublewordImmediateMaskInsert, operands: "$8, R3, $48, R4"},
		{mnemonic: OperationRotateLeftWordAndMask, operands: "$4, R3, $0x0000ffff, R4"},
		{mnemonic: OperationRotateLeftWordMaskInsert, operands: "$4, R3, $0x0000ffff, R4"},
		{mnemonic: OperationSignExtend8Bits, operands: "R3, R4"},
		{mnemonic: OperationSignExtend16Bits, operands: "R3, R4"},
		{mnemonic: OperationSignExtend32Bits, operands: "R3, R4"},
		{mnemonic: OperationCountLeadingZeros64Bits, operands: "R3, R4"},
		{mnemonic: OperationCountLeadingZeros32Bits, operands: "R3, R4"},
		{mnemonic: OperationPopulationCount64Bits, operands: "R3, R4"},
		{mnemonic: OperationPopulationCount32Bits, operands: "R3, R4"},
		{mnemonic: OperationPopulationCountBytes, operands: "R3, R4"},
		{mnemonic: OperationIntegerSelect, operands: "$2, R3, R4, R5"},
		{mnemonic: OperationCompare64Bits, operands: "R3, R4"},
		{mnemonic: OperationCompareUnsigned64Bits, operands: "R3, R4"},
		{mnemonic: OperationCompare32Bits, operands: "R3, R4"},
		{mnemonic: OperationCompareUnsigned32Bits, operands: "R3, R4"},
		{mnemonic: OperationTrapWord, operands: "$31, R3, R0"},
		{mnemonic: OperationTrapDoubleword, operands: "$31, R3, R4"},
		{mnemonic: OperationBranchIfEqual, operands: "done"},
		{mnemonic: OperationBranchIfNotEqual, operands: "done"},
		{mnemonic: OperationBranchIfLess, operands: "done"},
		{mnemonic: OperationBranchIfLessOrEqual, operands: "done"},
		{mnemonic: OperationBranchIfGreater, operands: "done"},
		{mnemonic: OperationBranchIfGreaterOrEqual, operands: "done"},
		{mnemonic: OperationBranchIfOverflow, operands: "done"},
		{mnemonic: OperationBranchIfNoOverflow, operands: "done"},
		{mnemonic: OperationBranchConditional, operands: "$12, 2, done"},
		{mnemonic: OperationBranchDecrementNotZero, operands: "done"},
		{mnemonic: OperationFloatCompareUnordered, operands: "F1, F2"},
		{mnemonic: OperationFloatAdd64Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatSubtract64Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMultiply64Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatDivide64Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatSquareRoot64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMultiplyAdd64Bits, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatMultiplySubtract64Bits, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatNegatedMultiplyAdd64Bits, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatNegatedMultiplySubtract64Bits, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatAdd32Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatSubtract32Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMultiply32Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatDivide32Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatSquareRoot32Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMultiplyAdd32Bits, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatAbsolute, operands: "F1, F2"},
		{mnemonic: OperationFloatNegate, operands: "F1, F2"},
		{mnemonic: OperationFloatCopySign, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatRoundToSingle, operands: "F1, F2"},
		{mnemonic: OperationFloatRoundToIntegerNearest, operands: "F1, F2"},
		{mnemonic: OperationFloatRoundToIntegerZero, operands: "F1, F2"},
		{mnemonic: OperationFloatRoundToIntegerPlus, operands: "F1, F2"},
		{mnemonic: OperationFloatRoundToIntegerMinus, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertToSignedInt64Zero, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertFromSignedInt64, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertFromUnsignedInt64, operands: "F1, F2"},
		{mnemonic: OperationVectorLoadDoubleword2X, operands: "(R3)(R0), V1"},
		{mnemonic: OperationVectorStoreDoubleword2X, operands: "V1, (R3)(R0)"},
		{mnemonic: OperationVectorLoadWord4X, operands: "(R3)(R0), V1"},
		{mnemonic: OperationVectorStoreWord4X, operands: "V1, (R3)(R0)"},
		{mnemonic: OperationVectorLoadSplatDoublewordX, operands: "(R3)(R0), V1"},
		{mnemonic: OperationMoveToVectorScalarDoubleword, operands: "R3, VS1"},
		{mnemonic: OperationMoveFromVectorScalarDoubleword, operands: "VS1, R3"},
		{mnemonic: OperationMoveFromVectorRegisterDoubleword, operands: "V1, R3"},
		{mnemonic: OperationMoveToVectorRegisterDoubleword, operands: "R3, V1"},
		{mnemonic: OperationVectorScalarPermuteDoublewordImmediate, operands: "V1, V1, $2, V2"},
		{mnemonic: OperationVectorScalarSelect, operands: "VS1, VS2, VS3, VS4"},
		{mnemonic: OperationVectorScalarShiftLeftDoubleImmediate, operands: "VS1, VS2, $1, VS3"},
		{mnemonic: OperationVectorScalarLogicalAnd, operands: "VS1, VS2, VS3"},
		{mnemonic: OperationVectorScalarLogicalAndComplement, operands: "VS1, VS2, VS3"},
		{mnemonic: OperationVectorScalarLogicalOr, operands: "VS1, VS2, VS3"},
		{mnemonic: OperationVectorScalarLogicalExclusiveOr, operands: "VS1, VS2, VS3"},
		{mnemonic: OperationVectorScalarLogicalNor, operands: "VS1, VS2, VS3"},
		{mnemonic: OperationVectorScalarSplatWord, operands: "VS1, $0, VS2"},
		{mnemonic: OperationVectorPermute, operands: "V1, V2, V3, V4"},
		{mnemonic: OperationVectorPermuteExclusiveOr, operands: "V1, V2, V3, V4"},
		{mnemonic: OperationVectorSelect, operands: "V1, V2, V3, V4"},
		{mnemonic: OperationVectorShiftLeftDoubleOctetImmediate, operands: "$4, V1, V2, V3"},
		{mnemonic: OperationVectorAnd, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorAndNot, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorOr, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorExclusiveOr, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorNor, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorAddByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorAddHalfword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorAddWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorAddDoubleword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorSubtractByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorSubtractHalfword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorSubtractWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorSubtractDoubleword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorMultiplyLowWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareEqualByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareEqualByteSetCR, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareEqualHalfword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareEqualWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareEqualDoubleword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareGreaterUnsignedByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareGreaterSignedByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareGreaterUnsignedWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareGreaterSignedWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareGreaterUnsignedDoubleword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareGreaterSignedDoubleword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorShiftLeftByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorShiftRightByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorShiftLeftWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorShiftRightWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorShiftLeftDoubleword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorShiftRightDoubleword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorSplatImmediateByte, operands: "$1, V1"},
		{mnemonic: OperationVectorSplatImmediateHalfword, operands: "$1, V1"},
		{mnemonic: OperationVectorSplatImmediateWord, operands: "$1, V1"},
		{mnemonic: OperationVectorSplatByte, operands: "$0, V1, V2"},
		{mnemonic: OperationVectorSplatHalfword, operands: "$0, V1, V2"},
		{mnemonic: OperationVectorSplatWord, operands: "$0, V1, V2"},
		{mnemonic: OperationVectorBitPermuteQuadword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorPopulationCountByte, operands: "V1, V2"},
		{mnemonic: OperationVectorPopulationCountDoubleword, operands: "V1, V2"},
		{mnemonic: OperationVectorCountLeadingZerosByte, operands: "V1, V2"},
		{mnemonic: OperationVectorCountLeadingZerosDoubleword, operands: "V1, V2"},
		{mnemonic: OperationVectorMergeEvenWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorMergeOddWord, operands: "V1, V2, V3"},
		{mnemonic: OperationBranchLink, operands: "done"},
		{mnemonic: OperationCall, operands: "·probe(SB)"},
		{mnemonic: OperationBranch, operands: "done"},
	}
}

func power9ProbeInstructions() []probeInstruction {
	return []probeInstruction{
		{mnemonic: OperationModuloSigned64Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationModuloUnsigned64Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationModuloSigned32Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationModuloUnsigned32Bits, operands: "R3, R4, R5"},
		{mnemonic: OperationCountTrailingZeros64Bits, operands: "R3, R4"},
		{mnemonic: OperationCountTrailingZeros32Bits, operands: "R3, R4"},
		{mnemonic: OperationCountTrailingZeros64BitsSetCondition, operands: "R3, R4"},
		{mnemonic: OperationCountTrailingZeros32BitsSetCondition, operands: "R3, R4"},
		{mnemonic: OperationAddExtendedAlternateCarry, operands: "R3, R4, $0, R5"},
		{mnemonic: OperationMultiplyAddLow64Bits, operands: "R3, R4, R5, R6"},
		{mnemonic: OperationMultiplyAddHighSigned64Bits, operands: "R3, R4, R5, R6"},
		{mnemonic: OperationMultiplyAddHighUnsigned64Bits, operands: "R3, R4, R5, R6"},
		{mnemonic: OperationSignExtend32BitsShiftLeftImmediate, operands: "$3, R3, R4"},
		{mnemonic: OperationSignExtend32BitsShiftLeftImmediateSetCondition, operands: "$3, R3, R4"},
		{mnemonic: OperationCompareEqualBytes, operands: "R3, R4, CR1"},
		{mnemonic: OperationSetBoolean, operands: "CR1, R3"},
		{mnemonic: OperationDeliverRandomNumber, operands: "$1, R3"},
		{mnemonic: OperationVectorLoadHalfword8X, operands: "(R3)(R0), VS1"},
		{mnemonic: OperationVectorStoreHalfword8X, operands: "VS1, (R3)(R0)"},
		{mnemonic: OperationVectorLoadLeftJustifiedWithLength, operands: "R3, R4, VS1"},
		{mnemonic: OperationVectorStoreLeftJustifiedWithLength, operands: "VS1, R3, R4"},
		{mnemonic: OperationMoveFromVectorScalarLowDoubleword, operands: "VS1, R3"},
		{mnemonic: OperationMoveToVectorScalarWordSplat, operands: "R3, VS1"},
		{mnemonic: OperationVectorScalarSplatImmediateByte, operands: "$255, VS1"},
		{mnemonic: OperationVectorScalarPermute, operands: "VS1, VS2, VS3"},
		{mnemonic: OperationVectorScalarByteReverseQuadword, operands: "VS1, VS2"},
		{mnemonic: OperationVectorScalarByteReverseDoubleword, operands: "VS1, VS2"},
		{mnemonic: OperationVectorScalarByteReverseWord, operands: "VS1, VS2"},
		{mnemonic: OperationVectorScalarByteReverseHalfword, operands: "VS1, VS2"},
		{mnemonic: OperationVectorCompareNotEqualByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareNotEqualByteSetCR, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareNotEqualHalfword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareNotEqualHalfwordSetCR, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareNotEqualWord, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareNotEqualWordSetCR, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareNotEqualOrZeroByte, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorCompareNotEqualOrZeroByteSetCR, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorBitPermuteDoubleword, operands: "V1, V2, V3"},
		{mnemonic: OperationVectorLoad, operands: "16(R3), V1"},
		{mnemonic: OperationVectorStore, operands: "V1, 16(R3)"},
		{mnemonic: OperationVectorLoadIndexed, operands: "R3, R0, V1"},
		{mnemonic: OperationVectorStoreIndexed, operands: "V1, R3, R0"},
		{mnemonic: OperationVectorLoadLeft, operands: "R3, R4, V1"},
		{mnemonic: OperationVectorStoreLeft, operands: "V1, R3, R4"},
		{mnemonic: OperationVectorLoadByte16X, operands: "(R3)(R0), V1"},
		{mnemonic: OperationVectorStoreByte16X, operands: "V1, (R3)(R0)"},
		{mnemonic: OperationMoveToVectorScalarDoublewords, operands: "R3, R4, VS1"},
		{mnemonic: OperationVectorPermuteRight, operands: "V1, V2, V3, V4"},
		{mnemonic: OperationVectorCountLeadingZeroLeastSignificantBitsByte, operands: "V1, R3"},
		{mnemonic: OperationVectorCountTrailingZeroLeastSignificantBitsByte, operands: "V1, R3"},
	}
}

func power10ProbeInstructions() []probeInstruction {
	return []probeInstruction{
		{mnemonic: OperationByteReverse64Bits, operands: "R3, R4"},
		{mnemonic: OperationByteReverse32Bits, operands: "R3, R4"},
		{mnemonic: OperationByteReverse16Bits, operands: "R3, R4"},
		{mnemonic: OperationVectorLoadPair, operands: "0(R3), VS2"},
		{mnemonic: OperationVectorStorePair, operands: "VS2, 0(R3)"},
		{mnemonic: OperationVectorScalarSplatImmediateWord, operands: "$42, VS1"},
		{mnemonic: OperationVectorMultiplyLowDoubleword, operands: "V1, V2, V3"},
	}
}

func assertAllMnemonicsProbed(t *testing.T, probed map[string]bool) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "mnemonics.go", nil, 0)
	require.NoError(t, err)
	for _, declaration := range file.Decls {
		generic, ok := declaration.(*ast.GenDecl)
		if !ok || generic.Tok != token.CONST {
			continue
		}
		for _, spec := range generic.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for index, name := range valueSpec.Names {
				if !name.IsExported() || index >= len(valueSpec.Values) {
					continue
				}
				literal, ok := valueSpec.Values[index].(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					continue
				}
				value, err := strconv.Unquote(literal.Value)
				require.NoError(t, err)
				require.Truef(t, probed[value], "constant %s (%q) is not probed by go tool asm", name.Name, value)
			}
		}
	}
}

func assembleProbe(t *testing.T, goarch string, goppc64 string, probes []probeInstruction) {
	t.Helper()
	lines := make([]string, 0, len(probes)+4)
	for _, probe := range probes {
		lines = append(lines, "\t"+probe.mnemonic+" "+probe.operands)
	}
	lines = append(lines, "done:", "\t"+OperationReturn,
		DirectiveData+" probeTbl<>+0(SB)/8, $0x1",
		DirectiveGlobal+" probeTbl<>(SB), RODATA|NOPTR, $8")
	source := "#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n" + strings.Join(lines, "\n") + "\n"
	asmprobe.Assemble(t, goarch, []string{"GOPPC64=" + goppc64}, source)
}
