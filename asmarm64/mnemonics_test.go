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

package asmarm64_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen/asmarm64"
)

const (
	executionProgram = `package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"os"
)

func vsub(dst, a, b, c *[16]byte)
func vcmhi(dst, a, b, c *[16]byte)
func vcmgt(dst, a, b, c *[16]byte)
func vext(dst, a, b, c *[16]byte)
func vbsl(dst, a, b, c *[16]byte)
func vbit(dst, a, b, c *[16]byte)
func vbif(dst, a, b, c *[16]byte)
func madd(a, b, c int64) int64
func msub(a, b, c int64) int64
func bic(a, b, c int64) int64
func sub(a, b, c int64) int64
func sdiv(a, b, c int64) int64
func udiv(a, b, c int64) int64
func csel(a, b, c int64) int64
func csinc(a, b, c int64) int64
func csneg(a, b, c int64) int64
func ror(a, b, c int64) int64
func clz(a, b, c int64) int64
func rbit(a, b, c int64) int64
func rev(a, b, c int64) int64
func fsubd(a, b, c float64) float64
func fdivd(a, b, c float64) float64
func fmaddd(a, b, c float64) float64
func fmsubd(a, b, c float64) float64
func fnmsubd(a, b, c float64) float64
func fmind(a, b, c float64) float64
func fminnmd(a, b, c float64) float64
func fcvtdsRoundTrip(a, b, c float64) float64
func scvtfs(a, b, c int64) float64
func ucvtfs(a, b, c int64) float64

var failures int

func int32s(values ...int32) *[16]byte {
	var vector [16]byte
	for index, value := range values {
		binary.LittleEndian.PutUint32(vector[4*index:], uint32(value))
	}
	return &vector
}

func sequence(start byte) *[16]byte {
	var vector [16]byte
	for index := range vector {
		vector[index] = start + byte(index)
	}
	return &vector
}

func check(name string, got, want any) {
	if fmt.Sprint(got) != fmt.Sprint(want) {
		failures++
		fmt.Printf("FAIL %s: got %v, want %v\n", name, got, want)
	}
}

func vector(kernel func(dst, a, b, c *[16]byte), a, b, c *[16]byte) [16]byte {
	var dst [16]byte
	kernel(&dst, a, b, c)
	return dst
}

func main() {
	a := int32s(10, -5, 7, 1)
	b := int32s(3, 2, 7, -1)
	zero := int32s(0, 0, 0, 0)
	check("VSUB", vector(vsub, a, b, zero), *int32s(7, -7, 0, 2))
	check("VCMHI", vector(vcmhi, a, b, zero), *int32s(-1, -1, 0, 0))
	check("VCMGT", vector(vcmgt, a, b, zero), *int32s(-1, 0, 0, -1))
	var extracted [16]byte
	copy(extracted[:], sequence(0)[4:])
	copy(extracted[12:], sequence(100)[:4])
	check("VEXT", vector(vext, sequence(0), sequence(100), zero), extracted)
	mask := int32s(-1, 0, 0x0f, 0)
	check("VBSL", vector(vbsl, int32s(0x11, 0x22, 0x33, 0x44), int32s(0x55, 0x66, 0x77, 0x88), mask), *int32s(0x11, 0x66, 0x73, 0x88))
	check("VBIT", vector(vbit, int32s(0x11, 0x22, 0x33, 0x44), mask, int32s(0x55, 0x66, 0x77, 0x88)), *int32s(0x11, 0x66, 0x73, 0x88))
	check("VBIF", vector(vbif, int32s(0x11, 0x22, 0x33, 0x44), mask, int32s(0x55, 0x66, 0x77, 0x88)), *int32s(0x55, 0x22, 0x37, 0x44))
	check("MADD", madd(100, 7, 3), 100+3*7)
	check("MSUB", msub(100, 7, 3), 100-3*7)
	check("BIC", bic(0xff, 0x0f, 0), 0xf0)
	check("SUB", sub(10, 3, 0), 7)
	check("SDIV", sdiv(-20, 4, 0), -5)
	check("UDIV", udiv(20, 4, 0), 5)
	check("CSEL taken", csel(1, 2, 5), 5)
	check("CSEL not taken", csel(3, 2, 5), 2)
	check("CSINC taken", csinc(1, 2, 5), 5)
	check("CSINC not taken", csinc(3, 2, 5), 2+1)
	check("CSNEG taken", csneg(1, 2, 5), 5)
	check("CSNEG not taken", csneg(3, 2, 5), -2)
	check("ROR", ror(0x0123456789abcdef, 8, 0), int64(bits.RotateLeft64(0x0123456789abcdef, -8)))
	check("CLZ", clz(0x00ff, 0, 0), int64(bits.LeadingZeros64(0x00ff)))
	check("RBIT", rbit(1, 0, 0), int64(bits.Reverse64(1)))
	check("REV", rev(0x0102030405060708, 0, 0), int64(bits.ReverseBytes64(0x0102030405060708)))
	check("FSUBD", fsubd(10, 3, 0), 7.0)
	check("FDIVD", fdivd(20, 4, 0), 5.0)
	check("FMADDD", fmaddd(100, 7, 3), 100+3*7.0)
	check("FMSUBD", fmsubd(100, 7, 3), 100-3*7.0)
	check("FNMSUBD", fnmsubd(100, 7, 3), 3*7.0-100)
	check("FMIND", fmind(2, 1, 0), 1.0)
	check("FMIND NaN", math.IsNaN(fmind(math.NaN(), 1, 0)), true)
	check("FMINNMD NaN", fminnmd(math.NaN(), 1, 0), 1.0)
	check("FCVTDS then FCVTSD", fcvtdsRoundTrip(0.1, 0, 0), float64(float32(0.1)))
	singleRounding := int64(1)<<60 | int64(1)<<36 | 1
	check("SCVTFS", scvtfs(singleRounding, 0, 0), float64((1<<60)+(1<<37)))
	check("SCVTFS negative", scvtfs(-3, 0, 0), -3.0)
	check("UCVTFS", ucvtfs(-1, 0, 0), float64(float32(uint64(math.MaxUint64))))
	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("PASS")
}
`
)

func TestDocumentedOperandOrderHoldsWhenExecuted(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("builds and runs arm64 kernels")
	}
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	var emulator string
	if runtime.GOOS != "linux" || runtime.GOARCH != "arm64" {
		emulator, err = exec.LookPath("qemu-aarch64-static")
		if err != nil {
			emulator, err = exec.LookPath("qemu-aarch64")
			if err != nil {
				t.Skip("no qemu-aarch64 emulator in PATH")
			}
		}
	}
	vectorKernel := func(name string, operation string) string {
		return "TEXT ·" + name + "(SB), NOSPLIT, $0-32\n" +
			"\tMOVD dst+0(FP), R0\n\tMOVD a+8(FP), R1\n\tMOVD b+16(FP), R2\n\tMOVD c+24(FP), R3\n" +
			"\tVLD1 (R1), [V1.B16]\n\tVLD1 (R2), [V2.B16]\n\tVLD1 (R3), [V0.B16]\n" +
			"\t" + operation + "\n\tVST1 [V0.B16], (R0)\n\tRET\n"
	}
	integerKernel := func(name string, operations ...string) string {
		return "TEXT ·" + name + "(SB), NOSPLIT, $0-32\n" +
			"\tMOVD a+0(FP), R1\n\tMOVD b+8(FP), R2\n\tMOVD c+16(FP), R3\n" +
			"\t" + strings.Join(operations, "\n\t") + "\n\tMOVD R4, ret+24(FP)\n\tRET\n"
	}
	floatKernel := func(name string, operation string) string {
		return "TEXT ·" + name + "(SB), NOSPLIT, $0-32\n" +
			"\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\tFMOVD c+16(FP), F3\n" +
			"\t" + operation + "\n\tFMOVD F4, ret+24(FP)\n\tRET\n"
	}
	integerToFloatKernel := func(name string, operation string) string {
		return "TEXT ·" + name + "(SB), NOSPLIT, $0-32\n" +
			"\tMOVD a+0(FP), R1\n" +
			"\t" + operation + " R1, F5\n\t" + asmarm64.OperationFloatConvertSingleToDouble + " F5, F4\n" +
			"\tFMOVD F4, ret+24(FP)\n\tRET\n"
	}
	kernels := []string{
		"#include \"textflag.h\"\n",
		vectorKernel("vsub", asmarm64.OperationVectorSubtract+" V2.S4, V1.S4, V0.S4"),
		vectorKernel("vcmhi", asmarm64.OperationVectorCompareUnsignedHigher+" V2.S4, V1.S4, V0.S4"),
		vectorKernel("vcmgt", asmarm64.OperationVectorCompareSignedGreater+" V2.S4, V1.S4, V0.S4"),
		vectorKernel("vext", asmarm64.OperationVectorExtract+" $4, V2.B16, V1.B16, V0.B16"),
		vectorKernel("vbsl", asmarm64.OperationVectorBitwiseSelect+" V2.B16, V1.B16, V0.B16"),
		vectorKernel("vbit", asmarm64.OperationVectorBitwiseInsertIfTrue+" V2.B16, V1.B16, V0.B16"),
		vectorKernel("vbif", asmarm64.OperationVectorBitwiseInsertIfFalse+" V2.B16, V1.B16, V0.B16"),
		integerKernel("madd", asmarm64.OperationMultiplyAdd+" R2, R1, R3, R4"),
		integerKernel("msub", asmarm64.OperationMultiplySubtract+" R2, R1, R3, R4"),
		integerKernel("bic", asmarm64.OperationBitwiseAndNot+" R2, R1, R4"),
		integerKernel("sub", asmarm64.OperationSubtract+" R2, R1, R4"),
		integerKernel("sdiv", asmarm64.OperationSignedDivide+" R2, R1, R4"),
		integerKernel("udiv", asmarm64.OperationUnsignedDivide+" R2, R1, R4"),
		integerKernel("csel", asmarm64.OperationCompare+" R2, R1", asmarm64.OperationConditionalSelect+" LT, R3, R2, R4"),
		integerKernel("csinc", asmarm64.OperationCompare+" R2, R1", asmarm64.OperationConditionalSelectIncrement+" LT, R3, R2, R4"),
		integerKernel("csneg", asmarm64.OperationCompare+" R2, R1", asmarm64.OperationConditionalSelectNegate+" LT, R3, R2, R4"),
		integerKernel("ror", asmarm64.OperationRotateRight+" R2, R1, R4"),
		integerKernel("clz", asmarm64.OperationCountLeadingZeros+" R1, R4"),
		integerKernel("rbit", asmarm64.OperationReverseBits+" R1, R4"),
		integerKernel("rev", asmarm64.OperationReverseBytes+" R1, R4"),
		floatKernel("fsubd", asmarm64.OperationFloatSubtractScalarDouble+" F2, F1, F4"),
		floatKernel("fdivd", asmarm64.OperationFloatDivideScalarDouble+" F2, F1, F4"),
		floatKernel("fmaddd", asmarm64.OperationFloatMultiplyAddScalarDouble+" F2, F1, F3, F4"),
		floatKernel("fmsubd", asmarm64.OperationFloatMultiplySubtractScalarDouble+" F2, F1, F3, F4"),
		floatKernel("fnmsubd", asmarm64.OperationFloatNegatedMultiplySubtractScalarDouble+" F2, F1, F3, F4"),
		floatKernel("fmind", asmarm64.OperationFloatMinimumScalarDouble+" F2, F1, F4"),
		floatKernel("fminnmd", asmarm64.OperationFloatMinimumNumberScalarDouble+" F2, F1, F4"),
		floatKernel("fcvtdsRoundTrip", asmarm64.OperationFloatConvertDoubleToSingle+" F1, F5\n\t"+
			asmarm64.OperationFloatConvertSingleToDouble+" F5, F4"),
		integerToFloatKernel("scvtfs", asmarm64.OperationSignedIntConvertToFloat32Bits),
		integerToFloatKernel("ucvtfs", asmarm64.OperationUnsignedIntConvertToFloat32Bits),
	}
	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "main.go"), []byte(executionProgram), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "kernels_arm64.s"), []byte(strings.Join(kernels, "\n")), 0o600))

	build := exec.CommandContext(t.Context(), goBinary, "build", "-buildvcs=false", "-o", "probe", ".")
	build.Dir = directory
	build.Env = append(os.Environ(), "GOWORK=off", "GOOS=linux", "GOARCH=arm64")
	output, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the probe failed:\n%s", output)

	probePath := filepath.Join(directory, "probe")
	var run *exec.Cmd
	if emulator == "" {
		run = exec.CommandContext(t.Context(), probePath)
	} else {
		run = exec.CommandContext(t.Context(), emulator, probePath)
	}
	output, err = run.CombinedOutput()
	require.NoErrorf(t, err, "running the probe failed:\n%s", output)
	require.Equal(t, "PASS\n", string(output))
}
