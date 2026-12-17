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

package asmamd64

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type probeInstruction struct {
	mnemonic string
	operands string
}

func TestAllMnemonicsAssemble(t *testing.T) {
	t.Parallel()

	scalarProbes := scalarProbeInstructions()
	simdProbes := simdProbeInstructions()

	probed := map[string]bool{
		DirectiveNoLocalPointers: true,
		OperationReturn:          true,
	}
	for _, list := range [][]probeInstruction{scalarProbes, simdProbes} {
		for _, probe := range list {
			probed[probe.mnemonic] = true
		}
	}
	assertAllMnemonicsProbed(t, probed)

	t.Run("scalar", func(t *testing.T) {
		t.Parallel()
		assembleProbe(t, "linux", "amd64", scalarProbes)
	})
	t.Run("simd", func(t *testing.T) {
		t.Parallel()
		assembleProbe(t, "linux", "amd64", simdProbes)
	})
}

func scalarProbeInstructions() []probeInstruction {
	return []probeInstruction{
		{mnemonic: OperationCompareStringByte, operands: ""},
		{mnemonic: OperationMoveStringQuad, operands: ""},
		{mnemonic: OperationRepeatStringPrefix, operands: ""},
		{mnemonic: OperationMoveStringQuad, operands: ""},
		{mnemonic: OperationRepeatStringPrefixInline, operands: OperationMoveStringQuad},
		{mnemonic: OperationAdd64Bits, operands: "AX, BX"},
		{mnemonic: OperationAddScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationAddScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationAdjustStackPointer, operands: "$8"},
		{mnemonic: OperationAdjustStackPointer, operands: "$-8"},
		{mnemonic: OperationBitTestAndReset64Bits, operands: "AX, BX"},
		{mnemonic: OperationBitwiseAnd32Bits, operands: "AX, BX"},
		{mnemonic: OperationBitwiseAnd64Bits, operands: "AX, BX"},
		{mnemonic: OperationBitwiseAnd8Bits, operands: "AL, BL"},
		{mnemonic: OperationBitwiseExclusiveOr32Bits, operands: "AX, AX"},
		{mnemonic: OperationBitwiseNot64Bits, operands: "AX"},
		{mnemonic: OperationBitwiseOr64Bits, operands: "AX, BX"},
		{mnemonic: OperationBitwiseOr8Bits, operands: "AL, BL"},
		{mnemonic: OperationBitwiseXor64Bits, operands: "AX, BX"},
		{mnemonic: OperationCPUIdentification, operands: ""},
		{mnemonic: OperationCall, operands: "·probe(SB)"},
		{mnemonic: OperationCompare32Bits, operands: "AX, BX"},
		{mnemonic: OperationCompare64Bits, operands: "AX, BX"},
		{mnemonic: OperationCompare8Bits, operands: "AL, BL"},
		{mnemonic: OperationUnorderedCompareScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationConditionalMove64BitsIfCarryClear, operands: "AX, BX"},
		{mnemonic: OperationConditionalMove64BitsIfEqual, operands: "AX, BX"},
		{mnemonic: OperationConditionalMove64BitsIfNotEqual, operands: "AX, BX"},
		{mnemonic: OperationConvertQuadToOctword, operands: ""},
		{mnemonic: OperationConvertScalarDoubleToSingle, operands: "X1, X0"},
		{mnemonic: OperationConvertScalarSingleToDouble, operands: "X1, X0"},
		{mnemonic: OperationConvertSignedQuadToScalarDouble, operands: "AX, X0"},
		{mnemonic: OperationConvertSignedQuadToScalarSingle, operands: "AX, X0"},
		{mnemonic: OperationConvertTruncatedScalarDoubleToSignedQuad, operands: "X0, AX"},
		{mnemonic: OperationDecrement64Bits, operands: "AX"},
		{mnemonic: OperationDivideScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationDivideScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationExtendedGetControlRegister, operands: ""},
		{mnemonic: OperationIncrement64Bits, operands: "AX"},
		{mnemonic: OperationJump, operands: "done"},
		{mnemonic: OperationJumpIfAbove, operands: "done"},
		{mnemonic: OperationJumpIfAboveOrEqual, operands: "done"},
		{mnemonic: OperationJumpIfBelow, operands: "done"},
		{mnemonic: OperationJumpIfEqual, operands: "done"},
		{mnemonic: OperationJumpIfGreaterOrEqualSigned, operands: "done"},
		{mnemonic: OperationJumpIfGreaterSigned, operands: "done"},
		{mnemonic: OperationJumpIfGreaterSignedAlt, operands: "done"},
		{mnemonic: OperationJumpIfLessOrEqualSigned, operands: "done"},
		{mnemonic: OperationJumpIfLessSigned, operands: "done"},
		{mnemonic: OperationJumpIfLessSignedAlt, operands: "done"},
		{mnemonic: OperationJumpIfNotEqual, operands: "done"},
		{mnemonic: OperationJumpIfNotZero, operands: "done"},
		{mnemonic: OperationJumpIfSign, operands: "done"},
		{mnemonic: OperationJumpIfZero, operands: "done"},
		{mnemonic: OperationLoadEffectiveAddress64Bits, operands: "(AX), BX"},
		{mnemonic: OperationMaximumScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationMaximumScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationMinimumScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationMinimumScalarDouble, operands: "(AX), X0"},
		{mnemonic: OperationMinimumScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationMove16Bits, operands: "(AX), BX"},
		{mnemonic: OperationMove16To32BitsZeroExtended, operands: "(AX), BX"},
		{mnemonic: OperationMove16To64BitsSignExtended, operands: "(AX), BX"},
		{mnemonic: OperationMove16To64BitsZeroExtended, operands: "(AX), BX"},
		{mnemonic: OperationMove32Bits, operands: "(AX), BX"},
		{mnemonic: OperationMove32To64BitsSignExtended, operands: "(AX), BX"},
		{mnemonic: OperationMove32To64BitsZeroExtended, operands: "(AX), BX"},
		{mnemonic: OperationMove64Bits, operands: "AX, BX"},
		{mnemonic: OperationMove8Bits, operands: "(AX), BX"},
		{mnemonic: OperationMove8To32BitsZeroExtended, operands: "(AX), BX"},
		{mnemonic: OperationMove8To64BitsSignExtended, operands: "(AX), BX"},
		{mnemonic: OperationMove8To64BitsZeroExtended, operands: "(AX), BX"},
		{mnemonic: OperationMoveOpmask16Bits, operands: "K1, AX"},
		{mnemonic: OperationMoveScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationMoveScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationMultiplyScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationMultiplyScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationNegate64Bits, operands: "AX"},
		{mnemonic: OperationPopulationCount32Bits, operands: "AX, BX"},
		{mnemonic: OperationPopulationCount64Bits, operands: "AX, BX"},
		{mnemonic: OperationRoundScalarDouble, operands: "$0, X1, X0"},
		{mnemonic: OperationSetIfCarryClear, operands: "AL"},
		{mnemonic: OperationSetIfCarrySet, operands: "AL"},
		{mnemonic: OperationSetIfEqual, operands: "AL"},
		{mnemonic: OperationSetIfHigher, operands: "AL"},
		{mnemonic: OperationSetIfLowerOrSame, operands: "AL"},
		{mnemonic: OperationSetIfNotEqual, operands: "AL"},
		{mnemonic: OperationSetIfParityClear, operands: "AL"},
		{mnemonic: OperationSetIfParitySet, operands: "AL"},
		{mnemonic: OperationShiftLeft64Bits, operands: "$3, AX"},
		{mnemonic: OperationShiftRight32Bits, operands: "$3, AX"},
		{mnemonic: OperationShiftRight64Bits, operands: "$3, AX"},
		{mnemonic: OperationShiftRightArithmetic64Bits, operands: "$3, AX"},
		{mnemonic: OperationSignedDivide64Bits, operands: "BX"},
		{mnemonic: OperationSignedMultiply64Bits, operands: "BX, AX"},
		{mnemonic: OperationSquareRootScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationSquareRootScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationSubtract64Bits, operands: "AX, BX"},
		{mnemonic: OperationSubtractScalarDouble, operands: "X1, X0"},
		{mnemonic: OperationSubtractScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationTest64Bits, operands: "AX, BX"},
		{mnemonic: OperationTest8Bits, operands: "AL, BL"},
		{mnemonic: OperationUnorderedCompareScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationUnsignedDivide64Bits, operands: "BX"},
		{mnemonic: OperationUnsignedMultiply64Bits, operands: "BX"},
	}
}

func simdProbeInstructions() []probeInstruction {
	return []probeInstruction{
		{mnemonic: OperationAddPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexAddPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationAddPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexAddPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationAddPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexAddPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationAddPackedQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexAddPackedQuadwords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationAddPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationAddPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationSubtractPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexSubtractPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationSubtractPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexSubtractPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationSubtractPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexSubtractPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationSubtractPackedQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexSubtractPackedQuadwords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationSubtractPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationMultiplyLowPackedWords, operands: "X1, X0"},
		{mnemonic: OperationMultiplyLowPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationMultiplyUnsignedPackedDoublewordsToQuadwords, operands: "X1, X0"},
		{mnemonic: OperationMultiplyPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationMultiplyPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationVexMultiplyLowPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexMultiplyLowPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexMultiplyUnsignedPackedDoublewordsToQuadwords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationBitwiseAndPacked, operands: "X1, X0"},
		{mnemonic: OperationVexBitwiseAndPacked, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationBitwiseAndNotPacked, operands: "X1, X0"},
		{mnemonic: OperationVexBitwiseAndNotPacked, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationBitwiseOrPacked, operands: "X1, X0"},
		{mnemonic: OperationVexBitwiseOrPacked, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationBitwiseXorPacked, operands: "X1, X0"},
		{mnemonic: OperationVexBitwiseXorPacked, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationEvexBitwiseXorPackedDoublewords, operands: "Z1, Z2, Z0"},
		{mnemonic: OperationXorPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationXorPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationShiftLeftPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexShiftLeftPackedWords, operands: "X3, Y1, Y0"},
		{mnemonic: OperationShiftLeftPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexShiftLeftPackedDoublewords, operands: "X3, Y1, Y0"},
		{mnemonic: OperationShiftLeftPackedQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexShiftLeftPackedQuadwords, operands: "X3, Y1, Y0"},
		{mnemonic: OperationShiftRightLogicalPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexShiftRightLogicalPackedWords, operands: "X3, Y1, Y0"},
		{mnemonic: OperationShiftRightLogicalPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexShiftRightLogicalPackedDoublewords, operands: "X3, Y1, Y0"},
		{mnemonic: OperationShiftRightLogicalPackedQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexShiftRightLogicalPackedQuadwords, operands: "X3, Y1, Y0"},
		{mnemonic: OperationShiftRightArithmeticPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexShiftRightArithmeticPackedWords, operands: "X3, Y1, Y0"},
		{mnemonic: OperationShiftRightArithmeticPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexShiftRightArithmeticPackedDoublewords, operands: "X3, Y1, Y0"},
		{mnemonic: OperationVexShiftLeftVariablePackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexShiftLeftVariablePackedQuadwords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexShiftRightLogicalVariablePackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexShiftRightLogicalVariablePackedQuadwords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexShiftRightArithmeticVariablePackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationShiftRightLogicalDoubleQuadword, operands: "$4, X0"},
		{mnemonic: OperationShiftLeftLogicalDoubleQuadword, operands: "$4, X0"},
		{mnemonic: OperationMinimumUnsignedPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexMinimumUnsignedPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMaximumUnsignedPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexMaximumUnsignedPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMinimumSignedPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexMinimumSignedPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMaximumSignedPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexMaximumSignedPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMinimumSignedPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexMinimumSignedPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMaximumSignedPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexMaximumSignedPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMinimumUnsignedPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexMinimumUnsignedPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMaximumUnsignedPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexMaximumUnsignedPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMinimumSignedPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexMinimumSignedPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMaximumSignedPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexMaximumSignedPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMinimumUnsignedPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexMinimumUnsignedPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMaximumUnsignedPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexMaximumUnsignedPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationCompareEqualPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexCompareEqualPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationCompareGreaterSignedPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexCompareGreaterSignedPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationCompareEqualPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexCompareEqualPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationCompareGreaterSignedPackedWords, operands: "X1, X0"},
		{mnemonic: OperationVexCompareGreaterSignedPackedWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationCompareEqualPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexCompareEqualPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationCompareGreaterSignedPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexCompareGreaterSignedPackedDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationCompareEqualPackedQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexCompareEqualPackedQuadwords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationCompareGreaterSignedPackedQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexCompareGreaterSignedPackedQuadwords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationEvexCompareUnsignedPackedDoublewords, operands: "$1, Z1, Z2, K1"},
		{mnemonic: OperationBlendVariablePackedBytes, operands: "X0, X1, X2"},
		{mnemonic: OperationVexBlendVariablePackedBytes, operands: "Y3, Y1, Y2, Y0"},
		{mnemonic: OperationShufflePackedBytes, operands: "X1, X0"},
		{mnemonic: OperationShufflePackedDoubles, operands: "$0, X1, X0"},
		{mnemonic: OperationShufflePackedSingles, operands: "$0, X1, X0"},
		{mnemonic: OperationVexShufflePackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationMoveAlignedPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationMoveAlignedPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationMovePackedSinglesHighToLow, operands: "X1, X0"},
		{mnemonic: OperationMoveUnalignedPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationMoveUnalignedPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationMoveZeroExtendPackedBytesToWords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveZeroExtendPackedBytesToWords, operands: "X1, Y0"},
		{mnemonic: OperationMoveZeroExtendPackedBytesToDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveZeroExtendPackedBytesToDoublewords, operands: "X1, Y0"},
		{mnemonic: OperationMoveZeroExtendPackedBytesToQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveZeroExtendPackedBytesToQuadwords, operands: "X1, Y0"},
		{mnemonic: OperationMoveZeroExtendPackedWordsToDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveZeroExtendPackedWordsToDoublewords, operands: "X1, Y0"},
		{mnemonic: OperationMoveZeroExtendPackedWordsToQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveZeroExtendPackedWordsToQuadwords, operands: "X1, Y0"},
		{mnemonic: OperationMoveZeroExtendPackedDoublewordsToQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveZeroExtendPackedDoublewordsToQuadwords, operands: "X1, Y0"},
		{mnemonic: OperationMoveSignExtendPackedBytesToWords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveSignExtendPackedBytesToWords, operands: "X1, Y0"},
		{mnemonic: OperationMoveSignExtendPackedBytesToDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveSignExtendPackedBytesToDoublewords, operands: "X1, Y0"},
		{mnemonic: OperationMoveSignExtendPackedBytesToQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveSignExtendPackedBytesToQuadwords, operands: "X1, Y0"},
		{mnemonic: OperationMoveSignExtendPackedWordsToDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveSignExtendPackedWordsToDoublewords, operands: "X1, Y0"},
		{mnemonic: OperationMoveSignExtendPackedWordsToQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveSignExtendPackedWordsToQuadwords, operands: "X1, Y0"},
		{mnemonic: OperationMoveSignExtendPackedDoublewordsToQuadwords, operands: "X1, X0"},
		{mnemonic: OperationVexMoveSignExtendPackedDoublewordsToQuadwords, operands: "X1, Y0"},
		{mnemonic: OperationPackUnsignedSaturateWordsToBytes, operands: "X1, X0"},
		{mnemonic: OperationPackUnsignedSaturateDoublewordsToWords, operands: "X1, X0"},
		{mnemonic: OperationPackSignedSaturateWordsToBytes, operands: "X1, X0"},
		{mnemonic: OperationPackSignedSaturateDoublewordsToWords, operands: "X1, X0"},
		{mnemonic: OperationVexPackUnsignedSaturateWordsToBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexPackUnsignedSaturateDoublewordsToWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexPackSignedSaturateWordsToBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexPackSignedSaturateDoublewordsToWords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexBroadcastByte, operands: "X1, Y0"},
		{mnemonic: OperationVexBroadcastWord, operands: "X1, Y0"},
		{mnemonic: OperationVexBroadcastDoubleword, operands: "X1, Y0"},
		{mnemonic: OperationVexBroadcastQuadword, operands: "X1, Y0"},
		{mnemonic: OperationVexBroadcastScalarDouble, operands: "X1, Y0"},
		{mnemonic: OperationVexBroadcastScalarSingle, operands: "X1, Y0"},
		{mnemonic: OperationVexPermuteQuadwords, operands: "$0xd8, Y1, Y0"},
		{mnemonic: OperationVexPermuteDoublewords, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexGatherDoublewordIndexDoublewords, operands: "Y1, (AX)(Y2*4), Y0"},
		{mnemonic: OperationVexGatherDoublewordIndexQuadwords, operands: "Y1, (AX)(X2*8), Y0"},
		{mnemonic: OperationVexGatherQuadwordIndexDoublewords, operands: "X1, (AX)(Y2*4), X0"},
		{mnemonic: OperationVexGatherQuadwordIndexQuadwords, operands: "Y1, (AX)(Y2*8), Y0"},
		{mnemonic: OperationVexGatherDoublewordIndexPackedSingles, operands: "Y1, (AX)(Y2*4), Y0"},
		{mnemonic: OperationVexGatherDoublewordIndexPackedDoubles, operands: "Y1, (AX)(X2*8), Y0"},
		{mnemonic: OperationMoveMaskPackedBytes, operands: "X1, AX"},
		{mnemonic: OperationVexMove32Bits, operands: "AX, X0"},
		{mnemonic: OperationVexMoveMaskPackedBytes, operands: "Y1, AX"},
		{mnemonic: OperationVexMoveMaskPackedSingles, operands: "Y1, AX"},
		{mnemonic: OperationTestPacked, operands: "X1, X0"},
		{mnemonic: OperationVexTestPacked, operands: "Y1, Y0"},
		{mnemonic: OperationVexInsertInteger128, operands: "$1, X1, Y2, Y0"},
		{mnemonic: OperationVexExtractFloat128, operands: "$1, Y1, X0"},
		{mnemonic: OperationVexExtractInteger128, operands: "$1, Y1, X0"},
		{mnemonic: OperationVexBroadcastInteger128, operands: "(AX), Y0"},
		{mnemonic: OperationVexMoveUnalignedInteger, operands: "Y1, Y0"},
		{mnemonic: OperationMoveUnalignedInteger, operands: "X1, X0"},
		{mnemonic: OperationAbsolutePackedBytes, operands: "X1, X0"},
		{mnemonic: OperationAbsolutePackedWords, operands: "X1, X0"},
		{mnemonic: OperationAbsolutePackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationVexAbsolutePackedBytes, operands: "Y1, Y0"},
		{mnemonic: OperationVexAbsolutePackedWords, operands: "Y1, Y0"},
		{mnemonic: OperationVexAbsolutePackedDoublewords, operands: "Y1, Y0"},
		{mnemonic: OperationAddUnsignedSaturatePackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexAddUnsignedSaturatePackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationSubtractUnsignedSaturatePackedBytes, operands: "X1, X0"},
		{mnemonic: OperationSumAbsoluteDifferencesPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationVexSumAbsoluteDifferencesPackedBytes, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationShufflePackedDoublewords, operands: "$0, X1, X0"},
		{mnemonic: OperationVexShufflePackedDoublewords, operands: "$0, Y1, Y0"},
		{mnemonic: OperationUnpackHighPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationUnpackLowPackedBytes, operands: "X1, X0"},
		{mnemonic: OperationUnpackLowPackedWords, operands: "X1, X0"},
		{mnemonic: OperationUnpackLowPackedDoublewords, operands: "X1, X0"},
		{mnemonic: OperationUnpackLowPackedQuadwords, operands: "X1, X0"},
		{mnemonic: OperationUnpackHighPackedQuadwords, operands: "X1, X0"},
		{mnemonic: OperationMinimumPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationMaximumPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationMinimumPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationMaximumPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationDividePackedSingles, operands: "X1, X0"},
		{mnemonic: OperationDividePackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationSquareRootPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationSquareRootPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationBitwiseAndPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationBitwiseAndNotPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationBitwiseOrPackedSingles, operands: "X1, X0"},
		{mnemonic: OperationBitwiseAndPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationBitwiseAndNotPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationBitwiseOrPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationSubtractPackedDoubles, operands: "X1, X0"},
		{mnemonic: OperationConvertPackedDoublewordsToSingles, operands: "X1, X0"},
		{mnemonic: OperationConvertTruncatePackedSinglesToDoublewords, operands: "X1, X0"},
		{mnemonic: OperationConvertPackedDoublewordsToDoubles, operands: "X1, X0"},
		{mnemonic: OperationConvertTruncatePackedDoublesToDoublewords, operands: "X1, X0"},
		{mnemonic: OperationConvertPackedSinglesToDoubles, operands: "X1, X0"},
		{mnemonic: OperationConvertPackedDoublesToSingles, operands: "X1, X0"},
		{mnemonic: OperationComparePackedSingles, operands: "X1, X0, $1"},
		{mnemonic: OperationComparePackedDoubles, operands: "X1, X0, $4"},
		{mnemonic: OperationBlendVariablePackedSingles, operands: "X0, X1, X2"},
		{mnemonic: OperationBlendVariablePackedDoubles, operands: "X0, X1, X2"},
		{mnemonic: OperationVexAddPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexAddPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexAddScalarDouble, operands: "X1, X2, X0"},
		{mnemonic: OperationVexAddScalarSingle, operands: "X1, X2, X0"},
		{mnemonic: OperationVexDivideScalarSingle, operands: "X1, X2, X0"},
		{mnemonic: OperationVexFusedMultiplyAdd231PackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexFusedMultiplyAdd231PackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexFusedMultiplyAdd231ScalarSingle, operands: "X1, X2, X0"},
		{mnemonic: OperationVexMinimumPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexMaximumPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexMinimumPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexMaximumPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexMoveScalarDouble, operands: "X1, X2, X0"},
		{mnemonic: OperationVexMoveScalarSingle, operands: "X1, X2, X0"},
		{mnemonic: OperationVexMoveUnalignedPackedDoubles, operands: "Y1, Y0"},
		{mnemonic: OperationVexMoveUnalignedPackedSingles, operands: "Y1, Y0"},
		{mnemonic: OperationVexMultiplyPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexMultiplyPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexMultiplyScalarDouble, operands: "X1, X2, X0"},
		{mnemonic: OperationVexMultiplyScalarSingle, operands: "X1, X2, X0"},
		{mnemonic: OperationVexDividePackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexDividePackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexShufflePackedDoubles, operands: "$0, Y1, Y2, Y0"},
		{mnemonic: OperationVexShufflePackedSingles, operands: "$0, Y1, Y2, Y0"},
		{mnemonic: OperationVexSubtractPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexSubtractPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexSubtractScalarSingle, operands: "X1, X2, X0"},
		{mnemonic: OperationVexBitwiseAndPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexBitwiseAndNotPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexBitwiseOrPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexBitwiseAndPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexBitwiseAndNotPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexBitwiseOrPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexSquareRootPackedSingles, operands: "Y1, Y0"},
		{mnemonic: OperationVexSquareRootPackedDoubles, operands: "Y1, Y0"},
		{mnemonic: OperationVexSquareRootScalarSingle, operands: "X1, X2, X0"},
		{mnemonic: OperationVexConvertPackedDoublewordsToSingles, operands: "Y1, Y0"},
		{mnemonic: OperationVexConvertTruncatePackedSinglesToDoublewords, operands: "Y1, Y0"},
		{mnemonic: OperationVexConvertPackedDoublewordsToDoubles, operands: "X1, Y0"},
		{mnemonic: OperationVexConvertPackedSinglesToDoubles, operands: "X1, Y0"},
		{mnemonic: OperationVexConvertPackedDoublesToSingles, operands: "Y1, X0"},
		{mnemonic: OperationVexConvertTruncatePackedDoublesToDoublewords, operands: "Y1, X0"},
		{mnemonic: OperationVexComparePackedSingles, operands: "$1, Y1, Y2, Y0"},
		{mnemonic: OperationVexComparePackedDoubles, operands: "$4, Y1, Y2, Y0"},
		{mnemonic: OperationVexBlendVariablePackedSingles, operands: "Y3, Y1, Y2, Y0"},
		{mnemonic: OperationVexBlendVariablePackedDoubles, operands: "Y3, Y1, Y2, Y0"},
		{mnemonic: OperationVexUnorderedCompareScalarSingle, operands: "X1, X0"},
		{mnemonic: OperationVexXorPackedDoubles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexXorPackedSingles, operands: "Y1, Y2, Y0"},
		{mnemonic: OperationVexZeroUpper, operands: ""},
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

func assembleProbe(t *testing.T, goos string, goarch string, probes []probeInstruction) {
	t.Helper()
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	rootOutput, err := exec.CommandContext(t.Context(), goBinary, "env", "GOROOT").Output()
	require.NoError(t, err)
	lines := make([]string, 0, len(probes)+3)
	lines = append(lines, "\t"+DirectiveNoLocalPointers)
	for _, probe := range probes {
		if probe.operands == "" {
			lines = append(lines, "\t"+probe.mnemonic)
			continue
		}
		lines = append(lines, "\t"+probe.mnemonic+" "+probe.operands)
	}
	lines = append(lines, "done:", "\t"+OperationReturn)
	directory := t.TempDir()
	source := filepath.Join(directory, "probe.s")
	text := "#include \"funcdata.h\"\n#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n" +
		strings.Join(lines, "\n") + "\n"
	require.NoError(t, os.WriteFile(source, []byte(text), 0o600))
	include := filepath.Join(strings.TrimSpace(string(rootOutput)), "pkg", "include")
	command := exec.CommandContext(t.Context(), goBinary, "tool", "asm", "-p", "probe", "-I", include, "-o", filepath.Join(directory, "probe.o"), source)
	command.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)
	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "go tool asm rejected the probe:\n%s", output)
}
