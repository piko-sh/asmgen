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
func pblendvb(dst, a, b, mask *[16]byte)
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
func subq(a, b int64) int64
func cmpqGreater(a, b int64) int64
func ucomisdGreater(a, b float64) int64
func shlq(value, shift int64) int64
func vpsubd(dst, a, b *[16]byte)
func vpcmpgtd(dst, a, b *[16]byte)
func vpsravd(dst, a, b *[16]byte)
func vblendvps(dst, a, b, mask *[16]byte)
func vcmppdLess(dst, a, b *[16]byte)
func vpermd(dst, source, indices *[32]byte)
func hasAVX2() bool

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

func checkScalar(name string, got, want int64) {
	if got != want {
		failures++
		fmt.Printf("FAIL %s: got %d, want %d\n", name, got, want)
	}
}

func main() {
	a := int32s(10, -5, 7, 1<<30)
	b := int32s(3, 2, 7, -1)
	nan := float32(math.NaN())
	check("PSUBL", psubl, a, b, int32s(7, -7, 0, 1<<30+1))
	check("PCMPGTL", pcmpgtl, a, b, int32s(-1, 0, 0, -1))
	check("PANDN", pandn, int32s(0x0f, -1, 0, 0x55), int32s(0xff, 0x12, 0x34, 0xff), int32s(0xf0, 0, 0x34, 0xaa))
	var blended [16]byte
	pblendvb(&blended, int32s(1, 2, 3, 4), int32s(5, 6, 7, 8), int32s(-1, 0, 0x7f7f7f7f, -1))
	if blended != *int32s(5, 2, 3, 8) {
		failures++
		fmt.Printf("FAIL PBLENDVB: got %x\n", blended)
	}
	checkScalar("SUBQ", subq(10, 3), 7)
	checkScalar("CMPQ greater", cmpqGreater(10, 3), 1)
	checkScalar("CMPQ less", cmpqGreater(3, 10), 0)
	checkScalar("UCOMISD greater", ucomisdGreater(10, 3), 1)
	checkScalar("UCOMISD less", ucomisdGreater(3, 10), 0)
	checkScalar("SHLQ", shlq(3, 4), 48)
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
	avx2 := hasAVX2()
	if avx2 {
		check("VPSUBD", vpsubd, a, b, int32s(7, -7, 0, 1<<30+1))
		check("VPCMPGTD", vpcmpgtd, a, b, int32s(-1, 0, 0, -1))
		check("VPSRAVD", vpsravd, int32s(-64, 64, -1, 1<<30), int32s(2, 3, 31, 40), int32s(-16, 8, -1, 0))
		var dst [16]byte
		vblendvps(&dst, int32s(1, 2, 3, 4), int32s(5, 6, 7, 8), int32s(-1, 0, 1<<31-1, math.MinInt32))
		if dst != *int32s(1, 6, 7, 4) {
			failures++
			fmt.Printf("FAIL VBLENDVPS: got %x\n", dst)
		}
		check("VCMPPD LT", vcmppdLess, float64s(1, 5), float64s(2, 4), int32s(-1, -1, 0, 0))
		var source, indices, permuted [32]byte
		for lane := range 8 {
			binary.LittleEndian.PutUint32(source[4*lane:], uint32(100+lane))
			binary.LittleEndian.PutUint32(indices[4*lane:], uint32(7-lane))
		}
		vpermd(&permuted, &source, &indices)
		for lane := range 8 {
			got := binary.LittleEndian.Uint32(permuted[4*lane:])
			want := uint32(107 - lane)
			if got != want {
				failures++
				fmt.Printf("FAIL VPERMD lane %d: got %d, want %d\n", lane, got, want)
			}
		}
	}
	if failures > 0 {
		os.Exit(1)
	}
	if !avx2 {
		fmt.Println("PASS without AVX2")
		return
	}
	fmt.Println("PASS")
}
`
	avx2DetectionKernel = "TEXT ·hasAVX2(SB), NOSPLIT, $0-1\n" +
		"\tMOVB $0, ret+0(FP)\n\tMOVL $1, AX\n\tXORL CX, CX\n\t" + asmamd64.OperationCPUIdentification + "\n" +
		"\tANDL $0x18000000, CX\n\tCMPL CX, $0x18000000\n\tJNE unavailable\n" +
		"\tXORL CX, CX\n\t" + asmamd64.OperationExtendedGetControlRegister + "\n" +
		"\tANDL $6, AX\n\tCMPL AX, $6\n\tJNE unavailable\n" +
		"\tMOVL $7, AX\n\tXORL CX, CX\n\t" + asmamd64.OperationCPUIdentification + "\n" +
		"\tTESTL $0x20, BX\n\tJEQ unavailable\n\tMOVB $1, ret+0(FP)\n" +
		"unavailable:\n\tRET\n"
	passWithoutAVX2 = "PASS without AVX2\n"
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
		avx2DetectionKernel,
		sse("psubl", asmamd64.OperationSubtractPackedDoublewords),
		sse("pcmpgtl", asmamd64.OperationCompareGreaterSignedPackedDoublewords),
		sse("pandn", asmamd64.OperationBitwiseAndNotPacked),
		kernel("pblendvb", "$0-32", asmamd64.OperationBlendVariablePackedBytes+" X0, X1, X2",
			"MOVOU (SI), X2\n\tMOVOU (BX), X1\n\tMOVQ mask+24(FP), DX\n\tMOVOU (DX), X0", "MOVOU X2, (DI)"),
		"TEXT ·subq(SB), NOSPLIT, $0-24\n\tMOVQ a+0(FP), AX\n\tMOVQ b+8(FP), BX\n\t" +
			asmamd64.OperationSubtract64Bits + " BX, AX\n\tMOVQ AX, ret+16(FP)\n\tRET\n",
		"TEXT ·cmpqGreater(SB), NOSPLIT, $0-24\n\tMOVQ a+0(FP), AX\n\tMOVQ b+8(FP), BX\n\tXORQ CX, CX\n\t" +
			asmamd64.OperationCompare64Bits + " AX, BX\n\t" + asmamd64.OperationJumpIfLessOrEqualSigned +
			" done\n\tMOVQ $1, CX\ndone:\n\tMOVQ CX, ret+16(FP)\n\tRET\n",
		"TEXT ·ucomisdGreater(SB), NOSPLIT, $0-24\n\tMOVSD a+0(FP), X0\n\tMOVSD b+8(FP), X1\n\tXORQ CX, CX\n\t" +
			asmamd64.OperationUnorderedCompareScalarDouble + " X1, X0\n\t" + asmamd64.OperationJumpIfAbove +
			" above\n\tMOVQ CX, ret+16(FP)\n\tRET\nabove:\n\tMOVQ $1, CX\n\tMOVQ CX, ret+16(FP)\n\tRET\n",
		"TEXT ·shlq(SB), NOSPLIT, $0-24\n\tMOVQ value+0(FP), AX\n\tMOVQ shift+8(FP), CX\n\t" +
			asmamd64.OperationShiftLeft64Bits + " CX, AX\n\tMOVQ AX, ret+16(FP)\n\tRET\n",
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
		kernel("vcmppdLess", "$0-24", asmamd64.OperationVexComparePackedDoubles+" $1, X1, X2, X0",
			"VMOVDQU (SI), X2\n\tVMOVDQU (BX), X1", "VMOVDQU X0, (DI)"),
		kernel("vpermd", "$0-24", asmamd64.OperationVexPermuteDoublewords+" Y1, Y2, Y0",
			"VMOVDQU (SI), Y1\n\tVMOVDQU (BX), Y2", "VMOVDQU Y0, (DI)\n\tVZEROUPPER"),
	}
	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "main.go"), []byte(executionProgram), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "kernels_amd64.s"), []byte(strings.Join(kernels, "\n")), 0o600))

	build := exec.CommandContext(t.Context(), goBinary, "build", "-buildvcs=false", "-o", "probe", ".")
	build.Dir = directory
	build.Env = append(os.Environ(), "GOWORK=off", "GOOS="+runtime.GOOS, "GOARCH=amd64")
	output, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the probe failed:\n%s", output)

	output, err = exec.CommandContext(t.Context(), filepath.Join(directory, "probe")).CombinedOutput()
	require.NoErrorf(t, err, "running the probe failed:\n%s", output)
	if string(output) == passWithoutAVX2 {
		t.Skip("the CPU or operating system does not enable AVX2, so the VEX kernels were assembled but not executed")
	}
	require.Equal(t, "PASS\n", string(output))
}

func kernel(name string, frame string, operation string, loads string, store string) string {
	return "TEXT ·" + name + "(SB), NOSPLIT, " + frame + "\n" +
		"\tMOVQ dst+0(FP), DI\n\tMOVQ a+8(FP), SI\n\tMOVQ b+16(FP), BX\n" +
		"\t" + loads + "\n\t" + operation + "\n\t" + store + "\n\tRET\n"
}
