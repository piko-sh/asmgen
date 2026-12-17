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

package asms390x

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

func TestS390XMnemonicsAssemble(t *testing.T) {
	t.Parallel()

	probes := []probeInstruction{
		{mnemonic: DirectiveWord, operands: "$0xe7123000"},
		{mnemonic: DirectiveByte, operands: "$0x20"},
		{mnemonic: DirectiveByte, operands: "$0xe3"},
		{mnemonic: OperationMove64Bits, operands: "R2, R3"},
		{mnemonic: OperationMoveSigned32Bits, operands: "(R2), R3"},
		{mnemonic: OperationMoveUnsigned32Bits, operands: "(R2), R3"},
		{mnemonic: OperationMoveSigned16Bits, operands: "(R2), R3"},
		{mnemonic: OperationMoveUnsigned16Bits, operands: "(R2), R3"},
		{mnemonic: OperationMoveSigned8Bits, operands: "(R2), R3"},
		{mnemonic: OperationMoveUnsigned8Bits, operands: "(R2), R3"},
		{mnemonic: OperationMove64BitsByteReversed, operands: "(R2), R3"},
		{mnemonic: OperationMove32BitsByteReversed, operands: "(R2), R3"},
		{mnemonic: OperationMove16BitsByteReversed, operands: "(R2), R3"},
		{mnemonic: OperationLoadAddressRelativeLong, operands: "$·probe(SB), R2"},
		{mnemonic: OperationLoadOnCondition64Bits, operands: "$8, R2, R3"},
		{mnemonic: OperationFloatMove64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMove32Bits, operands: "F1, F2"},
		{mnemonic: OperationMoveFloat64ToInt64Bits, operands: "F1, R2"},
		{mnemonic: OperationMoveInt64BitsToFloat64, operands: "R2, F1"},
		{mnemonic: OperationAdd64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationAdd32Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationAddCarry64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationAddExtended64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationSubtract64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationSubtract32Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationSubtractCarry64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationSubtractExtended64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationNegate64Bits, operands: "R2, R3"},
		{mnemonic: OperationMultiply64Bits, operands: "R2, R3"},
		{mnemonic: OperationMultiply32Bits, operands: "R2, R3"},
		{mnemonic: OperationMultiplyHighSigned64Bits, operands: "R2, R3"},
		{mnemonic: OperationMultiplyHighUnsigned64Bits, operands: "R2, R3"},
		{mnemonic: OperationDivideSigned64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationDivideUnsigned64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationRemainderSigned64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationRemainderUnsigned64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationAnd64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationAnd32Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationOr64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationOr32Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationExclusiveOr64Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationExclusiveOr32Bits, operands: "R2, R3, R4"},
		{mnemonic: OperationShiftLeft64Bits, operands: "$3, R2, R3"},
		{mnemonic: OperationShiftRightLogical64Bits, operands: "$3, R2, R3"},
		{mnemonic: OperationShiftRightArithmetic64Bits, operands: "$3, R2, R3"},
		{mnemonic: OperationShiftLeft32Bits, operands: "$3, R2, R3"},
		{mnemonic: OperationShiftRightLogical32Bits, operands: "$3, R2, R3"},
		{mnemonic: OperationShiftRightArithmetic32Bits, operands: "$3, R2, R3"},
		{mnemonic: OperationRotateLeft64Bits, operands: "$3, R2, R3"},
		{mnemonic: OperationRotateLeft32Bits, operands: "$3, R2, R3"},
		{mnemonic: OperationRotateThenInsertSelectedBitsZero, operands: "$56, $63, $8, R2, R3"},
		{mnemonic: OperationFindLeftmostOne, operands: "R2, R4"},
		{mnemonic: OperationPopulationCountBytes, operands: "R2, R3"},
		{mnemonic: OperationCompare64Bits, operands: "R2, R3"},
		{mnemonic: OperationCompareUnsigned64Bits, operands: "R2, R3"},
		{mnemonic: OperationCompare32Bits, operands: "R2, R3"},
		{mnemonic: OperationCompareUnsigned32Bits, operands: "R2, R3"},
		{mnemonic: OperationCompareBranchEqual, operands: "R2, $0, done"},
		{mnemonic: OperationCompareBranchNotEqual, operands: "R2, $0, done"},
		{mnemonic: OperationCompareBranchLess, operands: "R2, R3, done"},
		{mnemonic: OperationCompareBranchLessOrEqual, operands: "R2, R3, done"},
		{mnemonic: OperationCompareBranchGreater, operands: "R2, R3, done"},
		{mnemonic: OperationCompareBranchGreaterOrEqual, operands: "R2, R3, done"},
		{mnemonic: OperationCompareUnsignedBranchEqual, operands: "R2, $0, done"},
		{mnemonic: OperationCompareUnsignedBranchNotEqual, operands: "R2, $0, done"},
		{mnemonic: OperationCompareUnsignedBranchLess, operands: "R2, R3, done"},
		{mnemonic: OperationCompareUnsignedBranchLessOrEqual, operands: "R2, R3, done"},
		{mnemonic: OperationCompareUnsignedBranchGreater, operands: "R2, R3, done"},
		{mnemonic: OperationCompareUnsignedBranchGreaterOrEqual, operands: "R2, R3, done"},
		{mnemonic: OperationBranchRelativeOnCondition, operands: "$14, done"},
		{mnemonic: OperationBranchIfEqual, operands: "done"},
		{mnemonic: OperationBranchIfNotEqual, operands: "done"},
		{mnemonic: OperationBranchIfLess, operands: "done"},
		{mnemonic: OperationBranchIfLessOrEqual, operands: "done"},
		{mnemonic: OperationBranchIfGreater, operands: "done"},
		{mnemonic: OperationBranchIfGreaterOrEqual, operands: "done"},
		{mnemonic: OperationBranchIfLessOrUnordered, operands: "done"},
		{mnemonic: OperationBranchIfLessOrEqualOrUnordered, operands: "done"},
		{mnemonic: OperationBranchIfOverflow, operands: "done"},
		{mnemonic: OperationFloatCompareUnordered, operands: "F1, F2"},
		{mnemonic: OperationFloatAdd64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatSubtract64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMultiply64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatDivide64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatSquareRoot64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatAdd32Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatSubtract32Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMultiply32Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatDivide32Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatSquareRoot32Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatAbsolute64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatNegate64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatCopySign64Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatConvertDoubleToSingle, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertSingleToDouble, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertFromInt64, operands: "R2, F1"},
		{mnemonic: OperationFloatConvertFromUint64, operands: "R2, F1"},
		{mnemonic: OperationFloatConvertToInt64, operands: "F1, R2"},
		{mnemonic: OperationVectorLoad, operands: "(R2), V16"},
		{mnemonic: OperationVectorStore, operands: "V16, (R2)"},
		{mnemonic: OperationVectorLoadRegister, operands: "V16, V17"},
		{mnemonic: OperationVectorZero, operands: "V16"},
		{mnemonic: OperationVectorOne, operands: "V16"},
		{mnemonic: OperationVectorLoadFromGeneralDoubleword, operands: "$0, R2, V16"},
		{mnemonic: OperationVectorExtractToGeneralDoubleword, operands: "$0, V16, R2"},
		{mnemonic: OperationVectorLoadFromGeneralPair, operands: "R2, R3, V16"},
		{mnemonic: OperationVectorReplicateByte, operands: "$0, V16, V17"},
		{mnemonic: OperationVectorReplicateHalfword, operands: "$0, V16, V17"},
		{mnemonic: OperationVectorReplicateWord, operands: "$0, V16, V17"},
		{mnemonic: OperationVectorReplicateDoubleword, operands: "$0, V16, V17"},
		{mnemonic: OperationVectorReplicateImmediateByte, operands: "$1, V16"},
		{mnemonic: OperationVectorReplicateImmediateWord, operands: "$1, V16"},
		{mnemonic: OperationVectorReplicateImmediateDoubleword, operands: "$1, V16"},
		{mnemonic: OperationVectorPermute, operands: "V16, V17, V18, V19"},
		{mnemonic: OperationVectorPermuteDoublewordImmediate, operands: "$4, V16, V17, V18"},
		{mnemonic: OperationVectorSelect, operands: "V16, V17, V18, V19"},
		{mnemonic: OperationVectorShiftLeftDoubleByByte, operands: "$4, V16, V17, V18"},
		{mnemonic: OperationVectorAnd, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorAndNot, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorOr, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorExclusiveOr, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorNor, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorAddByte, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorAddHalfword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorAddWord, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorAddDoubleword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorSubtractByte, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorSubtractHalfword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorSubtractWord, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorSubtractDoubleword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorMultiplyLowWord, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorCompareEqualByte, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorCompareEqualByteSetCC, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorCompareEqualWord, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorCompareEqualDoubleword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorCompareHighSignedByte, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorCompareHighUnsignedByte, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorFindElementEqualByte, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorFindElementEqualByteZero, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorFindAnyElementEqualByte, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorPopulationCount, operands: "V16, V17"},
		{mnemonic: OperationVectorCountLeadingZerosByte, operands: "V16, V17"},
		{mnemonic: OperationVectorCountLeadingZerosDoubleword, operands: "V16, V17"},
		{mnemonic: OperationVectorCountTrailingZerosByte, operands: "V16, V17"},
		{mnemonic: OperationVectorCountTrailingZerosDoubleword, operands: "V16, V17"},
		{mnemonic: OperationVectorFloatAddDoubleword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorFloatSubtractDoubleword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorFloatMultiplyDoubleword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorFloatDivideDoubleword, operands: "V16, V17, V18"},
		{mnemonic: OperationVectorFloatMultiplyAddDoubleword, operands: "V16, V17, V18, V19"},
		{mnemonic: OperationVectorFloatMultiplySubtractDoubleword, operands: "V16, V17, V18, V19"},
		{mnemonic: OperationVectorFloatSquareRootDoubleword, operands: "V16, V17"},
		{mnemonic: OperationVectorFloatMaximumDoubleword, operands: "$0, V16, V17, V18"},
		{mnemonic: OperationVectorFloatMinimumDoubleword, operands: "$0, V16, V17, V18"},
		{mnemonic: OperationVectorFloatMaximumWord, operands: "$0, V16, V17, V18"},
		{mnemonic: OperationVectorFloatMinimumWord, operands: "$0, V16, V17, V18"},
		{mnemonic: OperationBranchLink, operands: "done"},
		{mnemonic: OperationCall, operands: "·probe(SB)"},
		{mnemonic: OperationBranch, operands: "done"},
		{mnemonic: OperationJump, operands: "done"},
		{mnemonic: OperationLoadAddress, operands: "8(R2), R3"},
		{mnemonic: OperationLoadAddressLongDisplacement, operands: "-8(R2), R3"},
		{mnemonic: OperationLoadMultiple64Bits, operands: "(R2), R3, R4"},
		{mnemonic: OperationLoadMultiple32Bits, operands: "(R2), R3, R4"},
		{mnemonic: OperationCompareAndSwap32Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationCompareAndSwap64Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndAdd32Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndAdd64Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndAddUnsigned32Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndAddUnsigned64Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndAnd32Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndAnd64Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndOr32Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndOr64Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndExclusiveOr32Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationLoadAndExclusiveOr64Bits, operands: "R2, R3, (R4)"},
		{mnemonic: OperationCompareImmediateBranch64Bits, operands: "$8, R2, $1, done"},
		{mnemonic: OperationCompareImmediateBranch32Bits, operands: "$8, R2, $1, done"},
		{mnemonic: OperationCompareUnsignedImmediateBranch64Bits, operands: "$8, R2, $1, done"},
		{mnemonic: OperationCompareUnsignedImmediateBranch32Bits, operands: "$8, R2, $1, done"},
		{mnemonic: OperationBranchOnCount32Bits, operands: "R2, done"},
		{mnemonic: OperationBranchOnCount64Bits, operands: "R2, done"},
		{mnemonic: OperationFloatCompareOrdered, operands: "F1, F2"},
		{mnemonic: OperationFloatMultiplyAdd64Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMultiplyAdd32Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMultiplySubtract64Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMultiplySubtract32Bits, operands: "F1, F2, F3"},
		{mnemonic: OperationVectorLoadMultiple, operands: "(R2), V16, V19"},
		{mnemonic: OperationVectorStoreMultiple, operands: "V16, V19, (R2)"},
		{mnemonic: OperationVectorLoadWithLength, operands: "R3, (R2), V16"},
		{mnemonic: OperationVectorStoreWithLength, operands: "R3, V16, (R2)"},
		{mnemonic: OperationVectorStoreRightmostWithLength, operands: "V16, $6, 1(R2)"},
		{mnemonic: OperationVectorLoadToBlockBoundary, operands: "$0, (R2), V16"},
		{mnemonic: OperationVectorLoadLogicalElementAndZeroByte, operands: "(R2), V16"},
		{mnemonic: OperationVectorLoadLogicalElementAndZeroHalfword, operands: "(R2), V16"},
		{mnemonic: OperationVectorLoadLogicalElementAndZeroWord, operands: "(R2), V16"},
		{mnemonic: OperationVectorLoadLogicalElementAndZeroDoubleword, operands: "(R2), V16"},
		{mnemonic: OperationVectorLoadElementByte, operands: "$0, (R2), V16"},
		{mnemonic: OperationVectorLoadElementHalfword, operands: "$0, (R2), V16"},
		{mnemonic: OperationVectorLoadElementWord, operands: "$0, (R2), V16"},
		{mnemonic: OperationVectorLoadElementDoubleword, operands: "$0, (R2), V16"},
		{mnemonic: OperationVectorLoadElementImmediateByte, operands: "$0, $1, V16"},
		{mnemonic: OperationVectorLoadElementImmediateHalfword, operands: "$0, $1, V16"},
		{mnemonic: OperationVectorLoadElementImmediateWord, operands: "$0, $1, V16"},
		{mnemonic: OperationVectorLoadElementImmediateDoubleword, operands: "$0, $1, V16"},
		{mnemonic: OperationVectorStoreElementByte, operands: "$0, V16, (R2)"},
		{mnemonic: OperationVectorStoreElementHalfword, operands: "$0, V16, (R2)"},
		{mnemonic: OperationVectorStoreElementWord, operands: "$0, V16, (R2)"},
		{mnemonic: OperationVectorStoreElementDoubleword, operands: "$0, V16, (R2)"},
		{mnemonic: OperationVectorLoadAndReplicate, operands: "$0, (R2), V16"},
		{mnemonic: OperationVectorLoadAndReplicateByte, operands: "(R2), V16"},
		{mnemonic: OperationVectorLoadAndReplicateHalfword, operands: "(R2), V16"},
		{mnemonic: OperationVectorLoadAndReplicateWord, operands: "(R2), V16"},
		{mnemonic: OperationVectorLoadAndReplicateDoubleword, operands: "(R2), V16"},
		{mnemonic: OperationVectorGatherElementWord, operands: "$0, (R2)(V17*1), V16"},
		{mnemonic: OperationVectorGatherElementDoubleword, operands: "$0, (R2)(V17*1), V16"},
		{mnemonic: OperationVectorScatterElementWord, operands: "$0, V16, (R2)(V17*1)"},
		{mnemonic: OperationVectorScatterElementDoubleword, operands: "$0, V16, (R2)(V17*1)"},
		{mnemonic: OperationVectorLoadFromGeneralByte, operands: "$0, R2, V16"},
		{mnemonic: OperationVectorLoadFromGeneralHalfword, operands: "$0, R2, V16"},
		{mnemonic: OperationVectorLoadFromGeneralWord, operands: "$0, R2, V16"},
		{mnemonic: OperationVectorShiftLeftElementByte, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftLeftElementHalfword, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftLeftElementWord, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftLeftElementDoubleword, operands: "R2, V16, V17"},
		{mnemonic: OperationVectorShiftRightLogicalElementByte, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftRightLogicalElementHalfword, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftRightLogicalElementWord, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftRightLogicalElementDoubleword, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftRightArithmeticElementByte, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftRightArithmeticElementHalfword, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftRightArithmeticElementWord, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorShiftRightArithmeticElementDoubleword, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorRotateLeftElementByte, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorRotateLeftElementHalfword, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorRotateLeftElementWord, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorRotateLeftElementDoubleword, operands: "$1, V16, V17"},
		{mnemonic: OperationVectorElementCompareByte, operands: "V16, V17"},
		{mnemonic: OperationVectorElementCompareHalfword, operands: "V16, V17"},
		{mnemonic: OperationVectorElementCompareWord, operands: "V16, V17"},
		{mnemonic: OperationVectorElementCompareDoubleword, operands: "V16, V17"},
		{mnemonic: OperationVectorElementCompareUnsignedByte, operands: "V16, V17"},
		{mnemonic: OperationVectorElementCompareUnsignedHalfword, operands: "V16, V17"},
		{mnemonic: OperationVectorElementCompareUnsignedWord, operands: "V16, V17"},
		{mnemonic: OperationVectorElementCompareUnsignedDoubleword, operands: "V16, V17"},
		{mnemonic: OperationVectorFloatMaximumScalarDoubleword, operands: "$0, V16, V17, V18"},
		{mnemonic: OperationVectorFloatMinimumScalarDoubleword, operands: "$0, V16, V17, V18"},
		{mnemonic: OperationVectorFloatMaximumScalarWord, operands: "$0, V16, V17, V18"},
		{mnemonic: OperationVectorFloatMinimumScalarWord, operands: "$0, V16, V17, V18"},
		{mnemonic: OperationVectorMultiplySumUnsignedDoubleword, operands: "V16, V17, V18, V19"},
		{mnemonic: OperationVectorMultiplySumUnsignedEvenDoubleword, operands: "V16, V17, V18, V19"},
		{mnemonic: OperationVectorMultiplySumUnsignedOddDoubleword, operands: "V16, V17, V18, V19"},
		{mnemonic: OperationVectorMultiplySumUnsignedEvenOddDoubleword, operands: "V16, V17, V18, V19"},
		{mnemonic: OperationCipherMessageWithAuthentication, operands: "R2, R6, R4"},
		{mnemonic: OperationCipherMessageWithCounter, operands: "R2, R6, R4"},
		{mnemonic: OperationComputeDigitalSignatureAuthentication, operands: "R2, R4"},
	}
	probed := map[string]bool{
		DirectiveData:   true,
		DirectiveGlobal: true,
		OperationReturn: true,
	}
	for _, probe := range probes {
		probed[probe.mnemonic] = true
	}
	assertAllMnemonicsProbed(t, probed)

	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	rootOutput, err := exec.CommandContext(t.Context(), goBinary, "env", "GOROOT").Output()
	require.NoError(t, err)
	lines := make([]string, 0, len(probes)+2)
	for _, probe := range probes {
		lines = append(lines, "\t"+probe.mnemonic+" "+probe.operands)
	}
	lines = append(lines, "done:", "\t"+OperationReturn,
		DirectiveData+" probeTbl<>+0(SB)/8, $0x1",
		DirectiveGlobal+" probeTbl<>(SB), RODATA|NOPTR, $8")
	directory := t.TempDir()
	source := filepath.Join(directory, "probe.s")
	text := "#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n" + strings.Join(lines, "\n") + "\n"
	require.NoError(t, os.WriteFile(source, []byte(text), 0o600))
	include := filepath.Join(strings.TrimSpace(string(rootOutput)), "pkg", "include")
	command := exec.CommandContext(t.Context(), goBinary, "tool", "asm", "-p", "probe", "-I", include, "-o", filepath.Join(directory, "probe.o"), source)
	command.Env = append(os.Environ(), "GOOS=linux", "GOARCH=s390x")
	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "go tool asm (s390x) rejected the probe:\n%s", output)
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
