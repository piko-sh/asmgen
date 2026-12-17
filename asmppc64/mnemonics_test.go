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

package asmppc64_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen/asmppc64"
)

const (
	executionProgram = `package main

import (
	"fmt"
	"math"
	"os"
)

func sub(a, b int64) int64
func divd(a, b int64) int64
func andn(a, b int64) int64
func orn(a, b int64) int64
func sld(value, shift int64) int64
func cmpGreater(a, b int64) int64
func iselGreater(a, b, whenTrue, whenFalse int64) int64
func fsub(a, b float64) float64
func fdiv(a, b float64) float64
func fmadd(a, b, c float64) float64
func fmsub(a, b, c float64) float64
func fcpsgn(magnitude, sign float64) float64
func vandc(dst, a, b, c *[16]byte)
func vsububm(dst, a, b, c *[16]byte)
func vcmpgtub(dst, a, b, c *[16]byte)
func vsel(dst, a, b, c *[16]byte)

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

func main() {
	check("SUB", sub(10, 3), int64(7))
	check("DIVD", divd(-20, 4), int64(-5))
	check("ANDN", andn(0xff, 0x0f), int64(0xf0))
	check("ORN", orn(0x0f, ^int64(0x30)), int64(0x3f))
	check("SLD", sld(3, 4), int64(48))
	check("CMP greater", cmpGreater(10, 3), int64(1))
	check("CMP less", cmpGreater(3, 10), int64(0))
	check("ISEL true", iselGreater(10, 3, 111, 222), int64(111))
	check("ISEL false", iselGreater(3, 10, 111, 222), int64(222))
	check("FSUB", fsub(10, 3), 7.0)
	check("FDIV", fdiv(20, 4), 5.0)
	check("FMADD", fmadd(3, 100, 7), 3*7+100.0)
	check("FMSUB", fmsub(3, 100, 7), 3*7-100.0)
	check("FCPSGN negative", math.Float64bits(fcpsgn(5.0, -2.0)), math.Float64bits(-5.0))
	check("FCPSGN positive", math.Float64bits(fcpsgn(-5.0, 2.0)), math.Float64bits(5.0))

	var zero [16]byte
	left := [16]byte{10, 20, 30, 40, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	right := [16]byte{3, 25, 30, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
	var wantSub, wantCmp, wantAndNot, wantSel [16]byte
	mask := [16]byte{0xff, 0x00, 0x0f, 0xf0}
	for index := range 16 {
		wantSub[index] = left[index] - right[index]
		if left[index] > right[index] {
			wantCmp[index] = 0xff
		}
		wantAndNot[index] = left[index] &^ right[index]
		wantSel[index] = (left[index] &^ mask[index]) | (right[index] & mask[index])
	}
	check("VANDC", runVector(vandc, left, right, zero), wantAndNot)
	check("VSUBUBM", runVector(vsububm, left, right, zero), wantSub)
	check("VCMPGTUB", runVector(vcmpgtub, left, right, zero), wantCmp)
	check("VSEL", runVector(vsel, left, right, mask), wantSel)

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
		t.Skip("builds and runs ppc64 kernels")
	}
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}

	targets := []struct {
		goarch    string
		emulators []string
	}{
		{goarch: "ppc64le", emulators: []string{"qemu-ppc64le-static", "qemu-ppc64le"}},
		{goarch: "ppc64", emulators: []string{"qemu-ppc64-static", "qemu-ppc64"}},
	}

	for _, target := range targets {
		t.Run(target.goarch, func(t *testing.T) {
			t.Parallel()
			emulator := findEmulator(t, target.goarch, target.emulators)
			runExecutionTarget(t, goBinary, target.goarch, emulator)
		})
	}
}

func runExecutionTarget(t *testing.T, goBinary string, goarch string, emulator string) {
	t.Helper()

	vectorKernel := func(name string, instruction string) string {
		return "TEXT ·" + name + "(SB), NOSPLIT, $0-32\n" +
			"\tMOVD dst+0(FP), R3\n\tMOVD a+8(FP), R4\n\tMOVD b+16(FP), R5\n\tMOVD c+24(FP), R6\n" +
			"\tLXVD2X (R4)(R0), V1\n\tLXVD2X (R5)(R0), V2\n\tLXVD2X (R6)(R0), V3\n" +
			"\t" + instruction + "\n" +
			"\tSTXVD2X V4, (R3)(R0)\n\tRET\n"
	}

	kernels := []string{
		"#include \"textflag.h\"\n",
		"TEXT ·sub(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R3\n\tMOVD b+8(FP), R4\n\t" +
			asmppc64.OperationSubtract + " R4, R3, R5\n\tMOVD R5, ret+16(FP)\n\tRET\n",
		"TEXT ·divd(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R3\n\tMOVD b+8(FP), R4\n\t" +
			asmppc64.OperationDivideSigned64Bits + " R4, R3, R5\n\tMOVD R5, ret+16(FP)\n\tRET\n",
		"TEXT ·andn(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R3\n\tMOVD b+8(FP), R4\n\t" +
			asmppc64.OperationAndNot + " R4, R3, R5\n\tMOVD R5, ret+16(FP)\n\tRET\n",
		"TEXT ·orn(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R3\n\tMOVD b+8(FP), R4\n\t" +
			asmppc64.OperationOrNot + " R4, R3, R5\n\tMOVD R5, ret+16(FP)\n\tRET\n",
		"TEXT ·sld(SB), NOSPLIT, $0-24\n\tMOVD value+0(FP), R3\n\tMOVD shift+8(FP), R4\n\t" +
			asmppc64.OperationShiftLeft64Bits + " R4, R3, R5\n\tMOVD R5, ret+16(FP)\n\tRET\n",
		"TEXT ·cmpGreater(SB), NOSPLIT, $0-24\n\tMOVD a+0(FP), R3\n\tMOVD b+8(FP), R4\n\tMOVD $0, R5\n\t" +
			asmppc64.OperationCompare64Bits + " R3, R4\n\t" + asmppc64.OperationBranchIfLessOrEqual +
			" done\n\tMOVD $1, R5\ndone:\n\tMOVD R5, ret+16(FP)\n\tRET\n",
		"TEXT ·iselGreater(SB), NOSPLIT, $0-40\n\tMOVD a+0(FP), R3\n\tMOVD b+8(FP), R4\n\tMOVD whenTrue+16(FP), R5\n\tMOVD whenFalse+24(FP), R6\n\t" +
			asmppc64.OperationCompare64Bits + " R3, R4\n\t" + asmppc64.OperationIntegerSelect +
			" $1, R5, R6, R7\n\tMOVD R7, ret+32(FP)\n\tRET\n",
		"TEXT ·fsub(SB), NOSPLIT, $0-24\n\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\t" +
			asmppc64.OperationFloatSubtract64Bits + " F2, F1, F3\n\tFMOVD F3, ret+16(FP)\n\tRET\n",
		"TEXT ·fdiv(SB), NOSPLIT, $0-24\n\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\t" +
			asmppc64.OperationFloatDivide64Bits + " F2, F1, F3\n\tFMOVD F3, ret+16(FP)\n\tRET\n",
		"TEXT ·fmadd(SB), NOSPLIT, $0-32\n\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\tFMOVD c+16(FP), F3\n\t" +
			asmppc64.OperationFloatMultiplyAdd64Bits + " F1, F2, F3, F4\n\tFMOVD F4, ret+24(FP)\n\tRET\n",
		"TEXT ·fmsub(SB), NOSPLIT, $0-32\n\tFMOVD a+0(FP), F1\n\tFMOVD b+8(FP), F2\n\tFMOVD c+16(FP), F3\n\t" +
			asmppc64.OperationFloatMultiplySubtract64Bits + " F1, F2, F3, F4\n\tFMOVD F4, ret+24(FP)\n\tRET\n",
		"TEXT ·fcpsgn(SB), NOSPLIT, $0-24\n\tFMOVD magnitude+0(FP), F1\n\tFMOVD sign+8(FP), F2\n\t" +
			asmppc64.OperationFloatCopySign + " F1, F2, F3\n\tFMOVD F3, ret+16(FP)\n\tRET\n",
		vectorKernel("vandc", asmppc64.OperationVectorAndNot+" V1, V2, V4"),
		vectorKernel("vsububm", asmppc64.OperationVectorSubtractByte+" V1, V2, V4"),
		vectorKernel("vcmpgtub", asmppc64.OperationVectorCompareGreaterUnsignedByte+" V1, V2, V4"),
		vectorKernel("vsel", asmppc64.OperationVectorSelect+" V1, V2, V3, V4"),
	}

	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "main.go"), []byte(executionProgram), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "kernels_"+goarch+".s"), []byte(strings.Join(kernels, "\n")), 0o600))

	build := exec.CommandContext(t.Context(), goBinary, "build", "-buildvcs=false", "-o", "probe", ".")
	build.Dir = directory
	build.Env = append(os.Environ(), "GOWORK=off", "GOOS=linux", "GOARCH="+goarch, "GOPPC64=power8")
	output, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the %s probe failed:\n%s", goarch, output)

	probePath := filepath.Join(directory, "probe")
	var run *exec.Cmd
	if emulator == "" {
		run = exec.CommandContext(t.Context(), probePath)
	} else {
		run = exec.CommandContext(t.Context(), emulator, probePath)
	}
	output, err = run.CombinedOutput()
	require.NoErrorf(t, err, "running the %s probe failed:\n%s", goarch, output)
	require.Equal(t, "PASS\n", string(output))
}

func findEmulator(t *testing.T, goarch string, candidates []string) string {
	t.Helper()
	if runtime.GOOS == "linux" && runtime.GOARCH == goarch {
		return ""
	}
	for _, candidate := range candidates {
		path, err := exec.LookPath(candidate)
		if err == nil {
			return path
		}
	}
	t.Skipf("no emulator found in PATH for %s", goarch)
	return ""
}
