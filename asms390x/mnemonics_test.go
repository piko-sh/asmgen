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

package asms390x_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen/asms390x"
)

const (
	executionProgram = `package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
)

func sub(a, b int64) int64
func divd(a, b int64) int64
func modd(a, b int64) int64
func sld(value, shift int64) int64
func cmpGreater(a, b int64) int64
func cmpbgt(a, b int64) int64
func fsub(a, b float64) float64
func fdiv(a, b float64) float64
func cpsdr(sign, magnitude float64) float64
func fmadd(a, b, c float64) float64
func fmsub(a, b, c float64) float64
func vnc(dst, a, b, c *[16]byte)
func vsb(dst, a, b, c *[16]byte)
func vchb(dst, a, b, c *[16]byte)
func vsel(dst, a, b, c *[16]byte)
func vfsdb(dst, a, b, c *[16]byte)
func vfddb(dst, a, b, c *[16]byte)
func vfmadb(dst, a, b, c *[16]byte)

var failures int

func check(name string, got, want any) {
	if fmt.Sprint(got) != fmt.Sprint(want) {
		failures++
		fmt.Printf("FAIL %s: got %v, want %v\n", name, got, want)
	}
}

func runVector(kernel func(dst, a, b, c *[16]byte), a, b, c [16]byte) [16]byte {
	var dst [16]byte
	kernel(&dst, &a, &b, &c)
	return dst
}

func float64Pair(first, second float64) [16]byte {
	var out [16]byte
	binary.BigEndian.PutUint64(out[0:8], math.Float64bits(first))
	binary.BigEndian.PutUint64(out[8:16], math.Float64bits(second))
	return out
}

func main() {
	check("SUB", sub(10, 3), int64(7))
	check("DIVD", divd(-20, 4), int64(-5))
	check("MODD", modd(23, 5), int64(3))
	check("SLD", sld(3, 4), int64(48))
	check("CMP greater", cmpGreater(10, 3), int64(1))
	check("CMP less", cmpGreater(3, 10), int64(0))
	check("CMPBGT greater", cmpbgt(10, 3), int64(1))
	check("CMPBGT less", cmpbgt(3, 10), int64(0))
	check("FSUB", fsub(10, 3), 7.0)
	check("FDIV", fdiv(20, 4), 5.0)
	check("CPSDR negative", math.Float64bits(cpsdr(-2.0, 5.0)), math.Float64bits(-5.0))
	check("CPSDR positive", math.Float64bits(cpsdr(2.0, -5.0)), math.Float64bits(5.0))
	check("FMADD", fmadd(3, 7, 100), 121.0)
	check("FMSUB", fmsub(3, 7, 100), -79.0)

	var zero [16]byte
	left := [16]byte{10, 20, 0xfe, 40, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	right := [16]byte{3, 25, 1, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
	mask := [16]byte{0xff, 0x00, 0x0f, 0xf0}
	var wantAndNot, wantSub, wantCompare, wantSelect [16]byte
	for index := range 16 {
		wantAndNot[index] = left[index] &^ right[index]
		wantSub[index] = left[index] - right[index]
		if int8(left[index]) > int8(right[index]) {
			wantCompare[index] = 0xff
		}
		wantSelect[index] = (left[index] & mask[index]) | (right[index] &^ mask[index])
	}
	check("VNC", runVector(vnc, left, right, zero), wantAndNot)
	check("VSB", runVector(vsb, left, right, zero), wantSub)
	check("VCHB", runVector(vchb, left, right, zero), wantCompare)
	check("VSEL", runVector(vsel, left, right, mask), wantSelect)

	check("VFSDB", runVector(vfsdb, float64Pair(10, 3), float64Pair(3, 10), zero), float64Pair(7, -7))
	check("VFDDB", runVector(vfddb, float64Pair(20, 9), float64Pair(4, 3), zero), float64Pair(5, 3))
	check("VFMADB", runVector(vfmadb, float64Pair(3, 2), float64Pair(7, 5), float64Pair(100, 10)), float64Pair(121, 20))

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
		t.Skip("builds and runs s390x kernels")
	}
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	var emulator string
	if runtime.GOOS != "linux" || runtime.GOARCH != "s390x" {
		emulator, err = exec.LookPath("qemu-s390x-static")
		if err != nil {
			emulator, err = exec.LookPath("qemu-s390x")
			if err != nil {
				t.Skip("no qemu-s390x emulator in PATH")
			}
		}
	}

	vectorKernel := func(name string, instruction string) string {
		return "TEXT ·" + name + "(SB), NOSPLIT, $0-32\n" +
			"\tMOVD dst+0(FP), R2\n\tMOVD a+8(FP), R3\n\tMOVD b+16(FP), R4\n\tMOVD c+24(FP), R5\n" +
			"\tVL (R3), V16\n\tVL (R4), V17\n\tVL (R5), V18\n" +
			"\t" + instruction + "\n" +
			"\tVST V19, (R2)\n\tRET\n"
	}

	kernels := []string{
		"#include \"textflag.h\"\n",
		"TEXT ·sub(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R2\n\tMOVD b+8(FP), R3\n\t" +
			asms390x.OperationSubtract64Bits + " R3, R2, R4\n\tMOVD R4, ret+16(FP)\n\tRET\n",
		"TEXT ·divd(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R2\n\tMOVD b+8(FP), R3\n\t" +
			asms390x.OperationDivideSigned64Bits + " R3, R2, R4\n\tMOVD R4, ret+16(FP)\n\tRET\n",
		"TEXT ·modd(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R2\n\tMOVD b+8(FP), R3\n\t" +
			asms390x.OperationRemainderSigned64Bits + " R3, R2, R4\n\tMOVD R4, ret+16(FP)\n\tRET\n",
		"TEXT ·sld(SB), NOSPLIT, $0-24\n\tMOVD value+0(FP), R2\n\tMOVD shift+8(FP), R3\n\t" +
			asms390x.OperationShiftLeft64Bits + " R3, R2, R4\n\tMOVD R4, ret+16(FP)\n\tRET\n",
		"TEXT ·cmpGreater(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R2\n\tMOVD b+8(FP), R3\n\tMOVD $0, R4\n\t" +
			asms390x.OperationCompare64Bits + " R2, R3\n\t" + asms390x.OperationBranchIfLessOrEqual +
			" done\n\tMOVD $1, R4\ndone:\n\tMOVD R4, ret+16(FP)\n\tRET\n",
		"TEXT ·cmpbgt(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R2\n\tMOVD b+8(FP), R3\n\tMOVD $0, R4\n\t" +
			asms390x.OperationCompareBranchGreater + " R2, R3, greater\n\tMOVD R4, ret+16(FP)\n\tRET\ngreater:\n\tMOVD $1, R4\n\tMOVD R4, ret+16(FP)\n\tRET\n",
		"TEXT ·fsub(SB), NOSPLIT, $0-24\n\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\t" +
			asms390x.OperationFloatSubtract64Bits + " F2, F1\n\tFMOVD F1, ret+16(FP)\n\tRET\n",
		"TEXT ·fdiv(SB), NOSPLIT, $0-24\n\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\t" +
			asms390x.OperationFloatDivide64Bits + " F2, F1\n\tFMOVD F1, ret+16(FP)\n\tRET\n",
		"TEXT ·cpsdr(SB), NOSPLIT, $0-24\n\tFMOVD sign+0(FP), F1\n\tFMOVD magnitude+8(FP), F2\n\t" +
			asms390x.OperationFloatCopySign64Bits + " F1, F2, F3\n\tFMOVD F3, ret+16(FP)\n\tRET\n",
		"TEXT ·fmadd(SB), NOSPLIT, $0-32\n\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\tFMOVD c+16(FP), F3\n\t" +
			asms390x.OperationFloatMultiplyAdd64Bits + " F1, F2, F3\n\tFMOVD F3, ret+24(FP)\n\tRET\n",
		"TEXT ·fmsub(SB), NOSPLIT, $0-32\n\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\tFMOVD c+16(FP), F3\n\t" +
			asms390x.OperationFloatMultiplySubtract64Bits + " F1, F2, F3\n\tFMOVD F3, ret+24(FP)\n\tRET\n",
		vectorKernel("vnc", asms390x.OperationVectorAndNot+" V16, V17, V19"),
		vectorKernel("vsb", asms390x.OperationVectorSubtractByte+" V17, V16, V19"),
		vectorKernel("vchb", asms390x.OperationVectorCompareHighSignedByte+" V16, V17, V19"),
		vectorKernel("vsel", asms390x.OperationVectorSelect+" V16, V17, V18, V19"),
		vectorKernel("vfsdb", asms390x.OperationVectorFloatSubtractDoubleword+" V17, V16, V19"),
		vectorKernel("vfddb", asms390x.OperationVectorFloatDivideDoubleword+" V17, V16, V19"),
		vectorKernel("vfmadb", asms390x.OperationVectorFloatMultiplyAddDoubleword+" V16, V17, V18, V19"),
	}

	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "main.go"), []byte(executionProgram), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "kernels_s390x.s"), []byte(strings.Join(kernels, "\n")), 0o600))

	build := exec.CommandContext(t.Context(), goBinary, "build", "-buildvcs=false", "-o", "probe", ".")
	build.Dir = directory
	build.Env = append(os.Environ(), "GOWORK=off", "GOOS=linux", "GOARCH=s390x")
	output, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the s390x probe failed:\n%s", output)

	probePath := filepath.Join(directory, "probe")
	var run *exec.Cmd
	if emulator == "" {
		run = exec.CommandContext(t.Context(), probePath)
	} else {
		run = exec.CommandContext(t.Context(), emulator, probePath)
	}
	output, err = run.CombinedOutput()
	require.NoErrorf(t, err, "running the s390x probe failed:\n%s", output)
	require.Equal(t, "PASS\n", string(output))
}
