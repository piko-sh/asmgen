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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSIMDMnemonicsAssemble(t *testing.T) {
	t.Parallel()

	probes := []struct {
		mnemonic string
		operands string
	}{
		{mnemonic: OperationVectorAdd, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorSubtract, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorMultiply, operands: "V1.S4, V2.S4, V3.S4"},
		{mnemonic: OperationVectorBitwiseAnd, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorBitwiseOr, operands: "V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorBitClear, operands: "V1.B16, V2.B16, V3.B16"},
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
		{mnemonic: OperationVectorLoadPairs, operands: "(R1), [V1.B16, V2.B16]"},
		{mnemonic: OperationVectorLoadTriples, operands: "(R1), [V1.H8, V2.H8, V3.H8]"},
		{mnemonic: OperationVectorLoadQuads, operands: "(R1), [V1.S4, V2.S4, V3.S4, V4.S4]"},
		{mnemonic: OperationVectorStorePairs, operands: "[V1.B16, V2.B16], (R1)"},
		{mnemonic: OperationVectorStoreTriples, operands: "[V1.H8, V2.H8, V3.H8], (R1)"},
		{mnemonic: OperationVectorStoreQuads, operands: "[V1.S4, V2.S4, V3.S4, V4.S4], (R1)"},
		{mnemonic: OperationVectorExtract, operands: "$4, V1.B16, V2.B16, V3.B16"},
		{mnemonic: OperationVectorFloatAdd, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatAddPairwise, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatSubtract, operands: "V1.D2, V2.D2, V3.D2"},
		{mnemonic: OperationVectorFloatMultiply, operands: "V1.D2, V2.D2, V3.D2"},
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
	lines := make([]string, 0, len(probes))
	for _, probe := range probes {
		lines = append(lines, probe.mnemonic+" "+probe.operands)
	}
	assembleProbe(t, "linux", "arm64", lines)
}

func TestScalarMnemonicsAssemble(t *testing.T) {
	t.Parallel()

	probes := []struct {
		mnemonic string
		operands string
	}{
		{mnemonic: OperationMultiplyAdd, operands: "R1, R2, R3, R4"},
		{mnemonic: OperationMultiplySubtract, operands: "R1, R2, R3, R4"},
		{mnemonic: OperationCountLeadingZeros, operands: "R1, R2"},
		{mnemonic: OperationReverseBits, operands: "R1, R2"},
		{mnemonic: OperationReverseBytes, operands: "R1, R2"},
		{mnemonic: OperationRotateRight, operands: "R1, R2, R3"},
		{mnemonic: OperationRotateRight, operands: "$7, R2, R3"},
		{mnemonic: OperationConditionalSelectIncrement, operands: "EQ, R1, R2, R3"},
		{mnemonic: OperationConditionalSelectNegate, operands: "LT, R1, R2, R3"},
		{mnemonic: OperationFloatMultiplyAddScalarDouble, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatMultiplySubtractScalarDouble, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatNegatedMultiplySubtractScalarDouble, operands: "F1, F2, F3, F4"},
		{mnemonic: OperationFloatMinimumScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMaximumScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMinimumNumberScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatMaximumNumberScalarDouble, operands: "F1, F2, F3"},
		{mnemonic: OperationFloatConvertDoubleToSingle, operands: "F1, F2"},
		{mnemonic: OperationFloatConvertSingleToDouble, operands: "F1, F2"},
		{mnemonic: OperationSignedIntConvertToFloat32Bits, operands: "R1, F2"},
		{mnemonic: OperationUnsignedIntConvertToFloat32Bits, operands: "R1, F2"},
		{mnemonic: OperationSignedIntConvertToFloat64Bits, operands: "R1, F2"},
		{mnemonic: OperationUnsignedIntConvertToFloat64Bits, operands: "R1, F2"},
	}
	lines := make([]string, 0, len(probes))
	for _, probe := range probes {
		lines = append(lines, probe.mnemonic+" "+probe.operands)
	}
	assembleProbe(t, "linux", "arm64", lines)
}

func assembleProbe(t *testing.T, goos string, goarch string, lines []string) {
	t.Helper()
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	rootOutput, err := exec.Command(goBinary, "env", "GOROOT").Output()
	require.NoError(t, err)
	directory := t.TempDir()
	source := filepath.Join(directory, "probe.s")
	text := "#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n\t" + strings.Join(lines, "\n\t") + "\n\tRET\n"
	require.NoError(t, os.WriteFile(source, []byte(text), 0o600))
	include := filepath.Join(strings.TrimSpace(string(rootOutput)), "pkg", "include")
	command := exec.Command(goBinary, "tool", "asm", "-p", "probe", "-I", include, "-o", filepath.Join(directory, "probe.o"), source)
	command.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)
	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "go tool asm rejected the probe:\n%s", output)
}
