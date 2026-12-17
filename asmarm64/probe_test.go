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

package asmarm64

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
		assembleProbe(t, "linux", "arm64", scalarProbes)
	})
	t.Run("simd", func(t *testing.T) {
		t.Parallel()
		assembleProbe(t, "linux", "arm64", simdProbes)
	})
}

func scalarProbeInstructions() []probeInstruction {
	return []probeInstruction{
		{mnemonic: DirectiveWord, operands: "$0xd503201f"},
		{mnemonic: OperationAdd, operands: "R1, R2, R3"},
		{mnemonic: OperationArithmeticShiftRight, operands: "$3, R1, R2"},
		{mnemonic: OperationBitwiseAnd, operands: "R1, R2, R3"},
		{mnemonic: OperationBitwiseAndNot, operands: "R1, R2, R3"},
		{mnemonic: OperationBitwiseOr, operands: "R1, R2, R3"},
		{mnemonic: OperationBranch, operands: "done"},
		{mnemonic: OperationBranchAndLink, operands: "done"},
		{mnemonic: OperationBranchIfEqual, operands: "done"},
		{mnemonic: OperationBranchIfGreaterOrEqualSigned, operands: "done"},
		{mnemonic: OperationBranchIfGreaterSigned, operands: "done"},
		{mnemonic: OperationBranchIfHigher, operands: "done"},
		{mnemonic: OperationBranchIfHigherOrSame, operands: "done"},
		{mnemonic: OperationBranchIfLessOrEqualSigned, operands: "done"},
		{mnemonic: OperationBranchIfLessSigned, operands: "done"},
		{mnemonic: OperationBranchIfLower, operands: "done"},
		{mnemonic: OperationBranchIfNotEqual, operands: "done"},
		{mnemonic: OperationCompare, operands: "R1, R2"},
		{mnemonic: OperationCompareAndBranchIfNotZero, operands: "R1, done"},
		{mnemonic: OperationCompareAndBranchIfZero, operands: "R1, done"},
		{mnemonic: OperationConditionalSelect, operands: "EQ, R1, R2, R3"},
		{mnemonic: OperationConditionalSelectIncrement, operands: "EQ, R1, R2, R3"},
		{mnemonic: OperationConditionalSelectNegate, operands: "LT, R1, R2, R3"},
		{mnemonic: OperationConditionalSet, operands: "EQ, R1"},
		{mnemonic: OperationCountLeadingZeros, operands: "R1, R2"},
		{mnemonic: OperationExclusiveOr, operands: "R1, R2, R3"},
		{mnemonic: OperationFloatAbsolute64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatAddScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatAddScalarSingle, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatCompare64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertDoubleToSingle, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertSingleToDouble, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertToSignedInt64Bits, operands: "F1, R1"},
		{mnemonic: OperationFloatConvertToUnsignedInt64Bits, operands: "F1, R1"},
		{mnemonic: OperationFloatDivideScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatDivideScalarSingle, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMaximumNumberScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMaximumScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMinimumNumberScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMinimumScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMove32Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMove64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatMultiplyAddScalarDouble, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatMultiplyAddScalarSingle, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatMultiplyScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMultiplyScalarSingle, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMultiplySubtractScalarDouble, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatNegate64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatNegatedMultiplySubtractScalarDouble, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatRoundToMinus64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatRoundToNearestAway64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatRoundToPlus64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatRoundToZero64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatSquareRoot64Bits, operands: "F1, F2"},
		{mnemonic: OperationFloatSquareRootScalarSingle, operands: "F1, F2"},
		{mnemonic: OperationFloatSubtractScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatSubtractScalarSingle, operands: "F1, F2, F3"},
		{mnemonic: OperationJump, operands: "done"},
		{mnemonic: OperationLoadPair, operands: "(R1), (R2, R3)"},
		{mnemonic: OperationLogicalShiftLeft, operands: "$3, R1, R2"},
		{mnemonic: OperationLogicalShiftRight, operands: "$3, R1, R2"},
		{mnemonic: OperationLogicalShiftRight32Bits, operands: "$3, R1, R2"},
		{mnemonic: OperationMove16Bits, operands: "(R1), R2"},
		{mnemonic: OperationMove16BitsUnsigned, operands: "(R1), R2"},
		{mnemonic: OperationMove32Bits, operands: "(R1), R2"},
		{mnemonic: OperationMove32BitsUnsigned, operands: "(R1), R2"},
		{mnemonic: OperationMove64Bits, operands: "R1, R2"},
		{mnemonic: OperationMove8Bits, operands: "(R1), R2"},
		{mnemonic: OperationMove8BitsUnsigned, operands: "(R1), R2"},
		{mnemonic: OperationMoveNegated, operands: "R1, R2"},
		{mnemonic: OperationMultiply, operands: "R1, R2, R3"},
		{mnemonic: OperationMultiplyAdd, operands: "R1, R2, R3, R4"},
		{mnemonic: OperationMultiplySubtract, operands: "R1, R2, R3, R4"},
		{mnemonic: OperationNegate, operands: "R1, R2"},
		{mnemonic: OperationReverseBits, operands: "R1, R2"},
		{mnemonic: OperationReverseBytes, operands: "R1, R2"},
		{mnemonic: OperationRotateRight, operands: "R1, R2, R3"},
		{mnemonic: OperationRotateRight, operands: "$7, R2, R3"},
		{mnemonic: OperationSignedDivide, operands: "R1, R2, R3"},
		{mnemonic: OperationSignedIntConvertToFloat32Bits, operands: "R1, F2"},
		{mnemonic: OperationSignedIntConvertToFloat64Bits, operands: "R1, F2"},
		{mnemonic: OperationSignedMultiplyHigh, operands: "R1, R2, R3"},
		{mnemonic: OperationStorePair, operands: "(R2, R3), (R1)"},
		{mnemonic: OperationSubtract, operands: "R1, R2, R3"},
		{mnemonic: OperationTestBitAndBranchIfNotZero, operands: "$3, R1, done"},
		{mnemonic: OperationTestBitAndBranchIfZero, operands: "$3, R1, done"},
		{mnemonic: OperationUnsignedDivide, operands: "R1, R2, R3"},
		{mnemonic: OperationUnsignedIntConvertToFloat32Bits, operands: "R1, F2"},
		{mnemonic: OperationUnsignedIntConvertToFloat64Bits, operands: "R1, F2"},
		{mnemonic: OperationUnsignedMultiplyHigh, operands: "R1, R2, R3"},
	}
}

func simdProbeInstructions() []probeInstruction {
	return []probeInstruction{
		{mnemonic: OperationVectorAdd, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorSubtract, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorMultiply, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorBitwiseAnd, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorBitwiseOr, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorBitClear, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorExclusiveOr, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorBitwiseSelect, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorBitwiseInsertIfTrue, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorBitwiseInsertIfFalse, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorNegate, operands: "V1.S4, V2.S4"},
		{mnemonic: OperationVectorAbsolute, operands: "V1.S4, V2.S4"},
		{mnemonic: OperationVectorBitwiseNot, operands: "V1.B16, V2.B16"},
		{mnemonic: OperationVectorShiftLeftImmediate, operands: "$3, V1.H8, V2.H8"},
		{mnemonic: OperationVectorUnsignedShiftRightImmediate, operands: "$3, V1.S4, V2.S4"},
		{mnemonic: OperationVectorSignedShiftRightImmediate, operands: "$3, V1.D2, V2.D2"},
		{mnemonic: OperationVectorUnsignedShiftLeftRegister, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorSignedShiftLeftRegister, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorSignedMinimum, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorSignedMaximum, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorUnsignedMinimum, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorUnsignedMaximum, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorCompareEqual, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorCompareSignedGreater, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorCompareSignedGreaterOrEqual, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorCompareUnsignedHigher, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorCompareUnsignedHigherOrSame, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorDuplicate, operands: "R1, V1.S4"},
		{mnemonic: OperationVectorMove, operands: "V1.S[1], R2"},
		{mnemonic: OperationVectorMoveImmediate, operands: "$0, V1.B16"},
		{mnemonic: OperationVectorUnsignedExtendLong, operands: "V1.B8, V2.H8"},
		{mnemonic: OperationVectorUnsignedExtendLongUpper, operands: "V1.B16, V2.H8"},
		{mnemonic: OperationVectorSignedExtendLong, operands: "V1.H4, V2.S4"},
		{mnemonic: OperationVectorSignedExtendLongUpper, operands: "V1.S4, V2.D2"},
		{mnemonic: OperationVectorExtractNarrow, operands: "V1.H8, V2.B8"},
		{mnemonic: OperationVectorExtractNarrowUpper, operands: "V1.S4, V2.H8"},
		{mnemonic: OperationVectorSignedSaturatingExtractNarrow, operands: "V1.H8, V2.B8"},
		{mnemonic: OperationVectorSignedSaturatingExtractNarrowUpper, operands: "V1.H8, V2.B16"},
		{mnemonic: OperationVectorUnsignedSaturatingExtractNarrow, operands: "V1.S4, V2.H4"},
		{mnemonic: OperationVectorUnsignedSaturatingExtractNarrowUpper, operands: "V1.S4, V2.H8"},
		{mnemonic: OperationVectorSignedToUnsignedSaturatingExtractNarrow, operands: "V1.H8, V2.B8"},
		{mnemonic: OperationVectorSignedToUnsignedSaturatingExtractNarrowUpper, operands: "V1.H8, V2.B16"},
		{mnemonic: OperationVectorZipLow, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorZipHigh, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorUnzipEven, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorUnzipOdd, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorTransposeEven, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorTransposeOdd, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorTableLookup, operands: "V1.B16, [V16.B16, V17.B16, V18.B16, V19.B16], V2.B16"},
		{mnemonic: OperationVectorTableLookupExtension, operands: "V1.B16, [V16.B16, V17.B16, V18.B16, V19.B16], V2.B16"},
		{mnemonic: OperationVectorAddAcross, operands: "V1.S4, V2"},
		{mnemonic: OperationVectorUnsignedAddLongAcross, operands: "V1.B16, V2"},
		{mnemonic: OperationVectorUnsignedMinimumAcross, operands: "V1.B16, V2"},
		{mnemonic: OperationVectorUnsignedMaximumAcross, operands: "V1.H8, V2"},
		{mnemonic: OperationVectorSignedMinimumAcross, operands: "V1.S4, V2"},
		{mnemonic: OperationVectorSignedMaximumAcross, operands: "V1.B16, V2"},
		{mnemonic: OperationVectorAddPairwise, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorPopulationCount, operands: "V1.B16, V2.B16"},
		{mnemonic: OperationVectorLoadSingle, operands: "(R1), [V1.B16]"},
		{mnemonic: OperationVectorLoadPairs, operands: "(R1), [V1.B16, V2.B16]"},
		{mnemonic: OperationVectorLoadTriples, operands: "(R1), [V1.H8, V2.H8, V3.H8]"},
		{mnemonic: OperationVectorLoadQuads, operands: "(R1), [V1.S4, V2.S4, V3.S4, V4.S4]"},
		{mnemonic: OperationVectorStoreSingle, operands: "[V1.B16], (R1)"},
		{mnemonic: OperationVectorStorePairs, operands: "[V1.B16, V2.B16], (R1)"},
		{mnemonic: OperationVectorStoreTriples, operands: "[V1.H8, V2.H8, V3.H8], (R1)"},
		{mnemonic: OperationVectorStoreQuads, operands: "[V1.S4, V2.S4, V3.S4, V4.S4], (R1)"},
		{mnemonic: OperationVectorExtract, operands: "$4, V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorFloatAdd, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatAddPairwise, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatSubtract, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatMultiply, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFusedMultiplyAdd, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorFloatDivide, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatMinimum, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatMaximum, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatCompareEqual, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatCompareGreater, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatCompareGreaterOrEqual, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatAbsolute, operands: "V1.D2, V2.D2"},
		{mnemonic: OperationVectorFloatNegate, operands: "V1.D2, V2.D2"},
		{mnemonic: OperationVectorFloatSquareRoot, operands: "V1.D2, V2.D2"},
		{mnemonic: OperationVectorSignedConvertToFloat, operands: "V1.D2, V2.D2"},
		{mnemonic: OperationVectorUnsignedConvertToFloat, operands: "V1.D2, V2.D2"},
		{mnemonic: OperationVectorFloatConvertToSignedTowardsZero, operands: "V1.D2, V2.D2"},
		{mnemonic: OperationVectorFloatConvertToUnsignedTowardsZero, operands: "V1.D2, V2.D2"},
		{mnemonic: OperationVectorFloatConvertLong, operands: "V1.S2, V2.D2"},
		{mnemonic: OperationVectorFloatConvertLongUpper, operands: "V1.S4, V2.D2"},
		{mnemonic: OperationVectorFloatConvertNarrow, operands: "V1.D2, V2.S2"},
		{mnemonic: OperationVectorFloatConvertNarrowUpper, operands: "V1.D2, V2.S4"},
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
