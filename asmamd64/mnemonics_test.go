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

package asmamd64_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen/asmamd64"
)

const (
	executionProgram = `package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

func psubl(dst, a, b *[16]byte)
func pcmpgtl(dst, a, b *[16]byte)
func pandn(dst, a, b *[16]byte)
func divps(dst, a, b *[16]byte)
func cmppsLess(dst, a, b *[16]byte)
func cmppdLess(dst, a, b *[16]byte)
func minps(dst, a, b *[16]byte)
func minsd(dst, a, b *[16]byte)
func maxsd(dst, a, b *[16]byte)
func minss(dst, a, b *[16]byte)
func cvtsd2ss(dst, a, b *[16]byte)
func cvtss2sd(dst, a, b *[16]byte)
func cvtsq2ss(dst, a, b *[16]byte)
func vpsubd(dst, a, b *[16]byte)
func vpcmpgtd(dst, a, b *[16]byte)
func vpsravd(dst, a, b *[16]byte)
func vblendvps(dst, a, b, mask *[16]byte)

var failures int

func int32s(values ...int32) *[16]byte {
	var vector [16]byte
	for index, value := range values {
		binary.LittleEndian.PutUint32(vector[4*index:], uint32(value))
	}
	return &vector
}

func float32s(values ...float32) *[16]byte {
	var vector [16]byte
	for index, value := range values {
		binary.LittleEndian.PutUint32(vector[4*index:], math.Float32bits(value))
	}
	return &vector
}

func int64s(values ...int64) *[16]byte {
	var vector [16]byte
	for index, value := range values {
		binary.LittleEndian.PutUint64(vector[8*index:], uint64(value))
	}
	return &vector
}

func float64s(values ...float64) *[16]byte {
	var vector [16]byte
	for index, value := range values {
		binary.LittleEndian.PutUint64(vector[8*index:], math.Float64bits(value))
	}
	return &vector
}

func check(name string, kernel func(dst, a, b *[16]byte), a, b, want *[16]byte) {
	var dst [16]byte
	kernel(&dst, a, b)
	if dst != *want {
		failures++
		fmt.Printf("FAIL %s: got %x, want %x\n", name, dst, *want)
	}
}

func main() {
	a := int32s(10, -5, 7, 1<<30)
	b := int32s(3, 2, 7, -1)
	nan := float32(math.NaN())
	check("PSUBL", psubl, a, b, int32s(7, -7, 0, 1<<30+1))
	check("PCMPGTL", pcmpgtl, a, b, int32s(-1, 0, 0, -1))
	check("PANDN", pandn, int32s(0x0f, -1, 0, 0x55), int32s(0xff, 0x12, 0x34, 0xff), int32s(0xf0, 0, 0x34, 0xaa))
	check("DIVPS", divps, float32s(8, 9, -6, 1), float32s(2, 3, 3, 4), float32s(4, 3, -2, 0.25))
	check("CMPPS LT", cmppsLess, float32s(1, 5, 2, nan), float32s(2, 4, 2, 0), int32s(-1, 0, 0, 0))
	check("CMPPD LT", cmppdLess, float64s(1, 5), float64s(2, 4), int32s(-1, -1, 0, 0))
	check("MINPS", minps, float32s(nan, 1, 3, -0.0), float32s(1, nan, 2, 0), float32s(1, nan, 2, 0))
	negativeZero := math.Copysign(0, -1)
	check("MINSD", minsd, float64s(2, 7), float64s(1, 9), float64s(1, 7))
	check("MINSD NaN destination", minsd, float64s(math.NaN(), 7), float64s(1, 9), float64s(1, 7))
	check("MINSD signed zero", minsd, float64s(negativeZero, 7), float64s(0, 9), float64s(0, 7))
	check("MAXSD", maxsd, float64s(2, 7), float64s(1, 9), float64s(2, 7))
	check("MAXSD NaN destination", maxsd, float64s(math.NaN(), 7), float64s(1, 9), float64s(1, 7))
	check("MINSS", minss, float32s(nan, 5, 6, 7), float32s(3, 1, 1, 1), float32s(3, 5, 6, 7))
	check("CVTSD2SS", cvtsd2ss, float64s(0, 0), float64s(0.1, 0), float32s(0.1, 0, 0, 0))
	check("CVTSS2SD", cvtss2sd, float64s(0, 0), float32s(0.1, 0, 0, 0), float64s(float64(float32(0.1)), 0))
	singleRounding := int64(1)<<60 | int64(1)<<36 | 1
	check("CVTSQ2SS", cvtsq2ss, float64s(0, 0), int64s(singleRounding), float32s((1<<60)+(1<<37), 0, 0, 0))
	if len(os.Args) > 1 && os.Args[1] == "avx2" {
		check("VPSUBD", vpsubd, a, b, int32s(7, -7, 0, 1<<30+1))
		check("VPCMPGTD", vpcmpgtd, a, b, int32s(-1, 0, 0, -1))
		check("VPSRAVD", vpsravd, int32s(-64, 64, -1, 1<<30), int32s(2, 3, 31, 40), int32s(-16, 8, -1, 0))
		var dst [16]byte
		vblendvps(&dst, int32s(1, 2, 3, 4), int32s(5, 6, 7, 8), int32s(-1, 0, 1<<31-1, math.MinInt32))
		if dst != *int32s(1, 6, 7, 4) {
			failures++
			fmt.Printf("FAIL VBLENDVPS: got %x\n", dst)
		}
	}
	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("PASS")
}
`
)

func TestDocumentedOperandOrderHoldsWhenExecuted(t *testing.T) {
	t.Parallel()

	if runtime.GOARCH != "amd64" || testing.Short() {
		t.Skip("runs amd64 kernels natively")
	}
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	sse := func(name string, operation string) string {
		return kernel(name, "$0-24", operation+" X1, X0", "MOVOU (SI), X0\n\tMOVOU (BX), X1", "MOVOU X0, (DI)")
	}
	vex := func(name string, operation string) string {
		return kernel(name, "$0-24", operation+" X1, X2, X0", "VMOVDQU (SI), X2\n\tVMOVDQU (BX), X1", "VMOVDQU X0, (DI)")
	}
	kernels := []string{
		"#include \"textflag.h\"\n",
		sse("psubl", asmamd64.OperationSubtractPackedDoublewords),
		sse("pcmpgtl", asmamd64.OperationCompareGreaterSignedPackedDoublewords),
		sse("pandn", asmamd64.OperationBitwiseAndNotPacked),
		sse("divps", asmamd64.OperationDividePackedSingles),
		kernel("cmppsLess", "$0-24", asmamd64.OperationComparePackedSingles+" X1, X0, $1", "MOVOU (SI), X0\n\tMOVOU (BX), X1", "MOVOU X0, (DI)"),
		kernel("cmppdLess", "$0-24", asmamd64.OperationComparePackedDoubles+" X1, X0, $1", "MOVOU (SI), X0\n\tMOVOU (BX), X1", "MOVOU X0, (DI)"),
		sse("minps", asmamd64.OperationMinimumPackedSingles),
		sse("minsd", asmamd64.OperationMinimumScalarDouble),
		sse("maxsd", asmamd64.OperationMaximumScalarDouble),
		sse("minss", asmamd64.OperationMinimumScalarSingle),
		sse("cvtsd2ss", asmamd64.OperationConvertScalarDoubleToSingle),
		sse("cvtss2sd", asmamd64.OperationConvertScalarSingleToDouble),
		kernel("cvtsq2ss", "$0-24", asmamd64.OperationConvertSignedQuadToScalarSingle+" (BX), X0", "MOVOU (SI), X0", "MOVOU X0, (DI)"),
		vex("vpsubd", asmamd64.OperationVexSubtractPackedDoublewords),
		vex("vpcmpgtd", asmamd64.OperationVexCompareGreaterSignedPackedDoublewords),
		vex("vpsravd", asmamd64.OperationVexShiftRightArithmeticVariablePackedDoublewords),
		kernel("vblendvps", "$0-32", asmamd64.OperationVexBlendVariablePackedSingles+" X3, X1, X2, X0",
			"VMOVDQU (SI), X1\n\tVMOVDQU (BX), X2\n\tMOVQ mask+24(FP), DX\n\tVMOVDQU (DX), X3", "VMOVDQU X0, (DI)"),
	}
	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "main.go"), []byte(executionProgram), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "kernels_amd64.s"), []byte(strings.Join(kernels, "\n")), 0o600))

	build := exec.CommandContext(t.Context(), goBinary, "build", "-o", "probe", ".")
	build.Dir = directory
	build.Env = append(os.Environ(), "GOWORK=off", "GOOS=linux", "GOARCH=amd64")
	output, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the probe failed:\n%s", output)

	arguments := []string{}
	if cpuHasAVX2(t) {
		arguments = append(arguments, "avx2")
	}
	output, err = exec.CommandContext(t.Context(), filepath.Join(directory, "probe"), arguments...).CombinedOutput()
	require.NoErrorf(t, err, "running the probe failed:\n%s", output)
	require.Equal(t, "PASS\n", string(output))
}

func kernel(name string, frame string, operation string, loads string, store string) string {
	return "TEXT ·" + name + "(SB), NOSPLIT, " + frame + "\n" +
		"\tMOVQ dst+0(FP), DI\n\tMOVQ a+8(FP), SI\n\tMOVQ b+16(FP), BX\n" +
		"\t" + loads + "\n\t" + operation + "\n\t" + store + "\n\tRET\n"
}

func cpuHasAVX2(t *testing.T) bool {
	t.Helper()
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false
	}
	return strings.Contains(string(data), " avx2")
}
