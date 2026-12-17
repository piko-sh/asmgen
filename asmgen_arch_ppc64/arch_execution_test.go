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

package asmgen_arch_ppc64_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_ppc64"
	"piko.sh/asmgen/asmppc64"
)

const (
	ppc64ExecutionProgram = `package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"os"
)

func loadLE64(src []byte) uint64
func loadLE32(src []byte) uint32
func loadLE16(src []byte) uint16
func storeLE64(dst []byte, value uint64)
func loadBE64(src []byte) uint64
func loadBE32(src []byte) uint32
func loadBE16(src []byte) uint16
func storeLE32(dst []byte, value uint32)
func storeLE16(dst []byte, value uint16)
func storeBE64(dst []byte, value uint64)
func storeBE32(dst []byte, value uint32)
func storeBE16(dst []byte, value uint16)
func loadLE64Indexed(src []byte, index int64) uint64
func storeBE64Indexed(dst []byte, index int64, value uint64)
func byteSwap64(value uint64) uint64
func byteSwap64InPlace(value uint64) uint64
func byteSwap32(value uint32) uint32
func byteSwap16(value uint16) uint16
func addInt32(dst, a, b []int32)
func permuteLUT(src, dst []byte)
func shiftWindow(left, right, dst []byte)
func shiftWindow1(left, right, dst []byte)
func shiftWindow15(left, right, dst []byte)
func firstMatchBit(mask uint64) int64
func firstMatchZeroByte(haystack []byte) int64
func dispatchTable(index int64) int64
func vsxFloat64Ops(a, b, acc, outAdd, outSub, outMul, outDiv, outFMA, outSqrt []float64)
func vsxFloat32Ops(a, b, acc, outAdd, outMul, outFMA, outSqrt []float32)

var failures int

func check(name string, got, want any) {
	if fmt.Sprint(got) != fmt.Sprint(want) {
		failures++
		fmt.Printf("FAIL %s: got %v, want %v\n", name, got, want)
	}
}

func main() {
	wire := []byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08}
	check("loadLE64", loadLE64(wire), binary.LittleEndian.Uint64(wire))
	check("loadLE32", loadLE32(wire), binary.LittleEndian.Uint32(wire))
	check("loadLE16", loadLE16(wire), binary.LittleEndian.Uint16(wire))
	check("loadBE64", loadBE64(wire), binary.BigEndian.Uint64(wire))
	check("loadBE32", loadBE32(wire), binary.BigEndian.Uint32(wire))
	check("loadBE16", loadBE16(wire), binary.BigEndian.Uint16(wire))

	out := make([]byte, 8)
	storeLE64(out, 0x1122334455667788)
	check("storeLE64", binary.LittleEndian.Uint64(out), uint64(0x1122334455667788))
	storeBE32(out, 0xaabbccdd)
	check("storeBE32", binary.BigEndian.Uint32(out[:4]), uint32(0xaabbccdd))
	storeLE32(out, 0xaabbccdd)
	check("storeLE32", binary.LittleEndian.Uint32(out[:4]), uint32(0xaabbccdd))
	storeLE16(out, 0xbeef)
	check("storeLE16", binary.LittleEndian.Uint16(out[:2]), uint16(0xbeef))
	storeBE64(out, 0x1122334455667788)
	check("storeBE64", binary.BigEndian.Uint64(out), uint64(0x1122334455667788))
	storeBE16(out, 0xbeef)
	check("storeBE16", binary.BigEndian.Uint16(out[:2]), uint16(0xbeef))

	long := make([]byte, 24)
	for i := range long {
		long[i] = byte(i + 1)
	}
	check("loadLE64Indexed", loadLE64Indexed(long, 8), binary.LittleEndian.Uint64(long[8:]))
	indexed := make([]byte, 24)
	storeBE64Indexed(indexed, 16, 0x0102030405060708)
	check("storeBE64Indexed", binary.BigEndian.Uint64(indexed[16:]), uint64(0x0102030405060708))
	check("storeBE64Indexed untouched", binary.BigEndian.Uint64(indexed[8:16]), uint64(0))

	for _, value := range []uint64{0, 0x0123456789abcdef, 0x8000000000000001, 0xff00000000000000, ^uint64(0), 0xfedcba9876543210} {
		check(fmt.Sprintf("byteSwap64(%#x)", value), byteSwap64(value), bits.ReverseBytes64(value))
		check(fmt.Sprintf("byteSwap64InPlace(%#x)", value), byteSwap64InPlace(value), bits.ReverseBytes64(value))
	}
	check("byteSwap32", byteSwap32(0x12345678), bits.ReverseBytes32(0x12345678))
	check("byteSwap16", byteSwap16(0x1234), bits.ReverseBytes16(0x1234))

	a32 := []int32{1, -2, 300, 4000, 5, 6, 7, 8}
	b32 := []int32{10, 20, -30, 40, 50, 60, 70, 80}
	dst32 := make([]int32, len(a32))
	addInt32(dst32, a32, b32)
	for i := range a32 {
		check(fmt.Sprintf("addInt32[%d]", i), dst32[i], a32[i]+b32[i])
	}

	in16 := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	out16 := make([]byte, 16)
	permuteLUT(in16, out16)
	for i := range 16 {
		check(fmt.Sprintf("permuteLUT[%d]", i), out16[i], byte(15-i))
	}

	left := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	right := []byte{16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31}
	win := make([]byte, 16)
	shiftWindow(left, right, win)
	for i := range 16 {
		check(fmt.Sprintf("shiftWindow[%d]", i), win[i], byte(5+i))
	}
	shiftWindow1(left, right, win)
	for i := range 16 {
		check(fmt.Sprintf("shiftWindow1[%d]", i), win[i], byte(1+i))
	}
	shiftWindow15(left, right, win)
	for i := range 16 {
		check(fmt.Sprintf("shiftWindow15[%d]", i), win[i], byte(15+i))
	}

	check("firstMatchBit(0)", firstMatchBit(0), int64(64))
	check("firstMatchBit(all)", firstMatchBit(^uint64(0)), int64(0))
	check("firstMatchBit(1<<32|1<<31)", firstMatchBit((1<<32)|(1<<31)), int64(31))

	for _, pos := range []int{0, 1, 7, 8, 15, 16} {
		buf := make([]byte, 16)
		for i := range buf {
			buf[i] = 1
		}
		if pos < 16 {
			buf[pos] = 0
		}
		check(fmt.Sprintf("firstMatchZeroByte(%d)", pos), firstMatchZeroByte(buf), int64(pos))
	}

	check("dispatchTable(0)", dispatchTable(0), int64(111))
	check("dispatchTable(1)", dispatchTable(1), int64(222))

	fa := []float64{4.0, 9.0}
	fb := []float64{2.0, 3.0}
	facc := []float64{10.0, 20.0}
	oAdd, oSub, oMul, oDiv, oFMA, oSqrt := make([]float64, 2), make([]float64, 2), make([]float64, 2), make([]float64, 2), make([]float64, 2), make([]float64, 2)
	vsxFloat64Ops(fa, fb, facc, oAdd, oSub, oMul, oDiv, oFMA, oSqrt)
	check("xvadddp", oAdd, []float64{6.0, 12.0})
	check("xvsubdp", oSub, []float64{2.0, 6.0})
	check("xvmuldp", oMul, []float64{8.0, 27.0})
	check("xvdivdp", oDiv, []float64{2.0, 3.0})
	check("xvmaddadp", oFMA, []float64{18.0, 47.0})
	check("xvsqrtdp", oSqrt, []float64{math.Sqrt(4.0), math.Sqrt(9.0)})

	sa := []float32{4.0, 9.0, 16.0, 25.0}
	sb := []float32{1.0, 2.0, 3.0, 4.0}
	sacc := []float32{10.0, 20.0, 30.0, 40.0}
	soAdd, soMul, soFMA, soSqrt := make([]float32, 4), make([]float32, 4), make([]float32, 4), make([]float32, 4)
	vsxFloat32Ops(sa, sb, sacc, soAdd, soMul, soFMA, soSqrt)
	check("xvaddsp", soAdd, []float32{5.0, 11.0, 19.0, 29.0})
	check("xvmulsp", soMul, []float32{4.0, 18.0, 48.0, 100.0})
	check("xvmaddasp", soFMA, []float32{14.0, 38.0, 78.0, 140.0})
	check("xvsqrtsp", soSqrt, []float32{2.0, 3.0, 4.0, 5.0})

	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("PASS")
}
`
)

func TestGeneratedPPC64KernelsExecuteUnderQEMU(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("cross-compiles and runs ppc64/ppc64le binaries under QEMU")
	}
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}

	targets := []struct {
		adapter  *asmgen_arch_ppc64.PPC64Arch
		name     string
		goarch   string
		qemuName string
		cpuFlag  string
		goppc64  string
	}{
		{name: "ppc64le_power8", goarch: "ppc64le", qemuName: "qemu-ppc64le-static", cpuFlag: "power8", goppc64: "power8", adapter: asmgen_arch_ppc64.NewLittleEndian()},
		{name: "ppc64_power8", goarch: "ppc64", qemuName: "qemu-ppc64-static", cpuFlag: "power8", goppc64: "power8", adapter: asmgen_arch_ppc64.NewBigEndian()},
		{name: "ppc64le_power9", goarch: "ppc64le", qemuName: "qemu-ppc64le-static", cpuFlag: "power9", goppc64: "power9", adapter: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9))},
		{name: "ppc64_power9", goarch: "ppc64", qemuName: "qemu-ppc64-static", cpuFlag: "power9", goppc64: "power9", adapter: asmgen_arch_ppc64.NewBigEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9))},
		{name: "ppc64le_power10", goarch: "ppc64le", qemuName: "qemu-ppc64le-static", cpuFlag: "power10", goppc64: "power10", adapter: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10))},
		{name: "ppc64_power10", goarch: "ppc64", qemuName: "qemu-ppc64-static", cpuFlag: "power10", goppc64: "power10", adapter: asmgen_arch_ppc64.NewBigEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10))},
	}

	for _, target := range targets {
		t.Run(target.name, func(t *testing.T) {
			t.Parallel()
			qemuBinary, lookupErr := exec.LookPath(target.qemuName)
			if lookupErr != nil {
				t.Skipf("%s not found in PATH", target.qemuName)
			}

			files := asmgen.NewMemoryFileSystem()
			group := asmgen.FileGroup[*asmgen_arch_ppc64.PPC64Arch]{
				BaseName:  "probe",
				OutputDir: ".",
				Includes:  []string{"textflag.h"},
				Handlers:  ppc64ExecutionHandlers(),
			}
			require.NoError(t, asmgen.GenerateFiles(t.Context(),
				files,
				[]*asmgen_arch_ppc64.PPC64Arch{target.adapter},
				[]asmgen.FileGroup[*asmgen_arch_ppc64.PPC64Arch]{group},
				nil,
				nil,
			))
			fileName := "probe_" + target.goarch + ".s"
			assembly, ok := files.File(fileName)
			require.True(t, ok)

			directory := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(directory, "main.go"), []byte(ppc64ExecutionProgram), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(directory, fileName), assembly, 0o600))

			binaryPath := filepath.Join(directory, "probe.bin")
			build := exec.CommandContext(t.Context(), goBinary, "build", "-buildvcs=false", "-o", binaryPath, ".")
			build.Dir = directory
			build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "GOOS=linux", "GOARCH="+target.goarch, "GOPPC64="+target.goppc64)
			output, buildErr := build.CombinedOutput()
			require.NoErrorf(t, buildErr, "building %s failed:\n%s\n%s", target.name, output, assembly)

			run := exec.CommandContext(t.Context(), qemuBinary, "-cpu", target.cpuFlag, binaryPath)
			run.Dir = directory
			output, runErr := run.CombinedOutput()
			require.NoErrorf(t, runErr, "running %s under QEMU failed:\n%s", target.name, output)
			require.Equal(t, "PASS\n", string(output))
		})
	}
}

func ppc64ExecutionHandlers() []asmgen.HandlerDefinition[*asmgen_arch_ppc64.PPC64Arch] {
	const width = 8
	return []asmgen.HandlerDefinition[*asmgen_arch_ppc64.PPC64Arch]{
		{
			Name: "loadLE64", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "src_base+0(FP), R3")
				a.LoadLittleEndian64(e, "R3", "", "R4")
				e.Columned(width, asmppc64.OperationMove64Bits, "R4, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "loadLE32", Flags: "NOSPLIT", FrameSize: "$0-28",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "src_base+0(FP), R3")
				a.LoadLittleEndian32ZeroExtend(e, "R3", "", "R4")
				e.Columned(width, asmppc64.OperationMoveSigned32Bits, "R4, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "loadLE16", Flags: "NOSPLIT", FrameSize: "$0-26",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "src_base+0(FP), R3")
				a.LoadLittleEndian16ZeroExtend(e, "R3", "", "R4")
				e.Columned(width, asmppc64.OperationMoveSigned16Bits, "R4, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "storeLE64", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "value+24(FP), R4")
				a.StoreLittleEndian64(e, "R4", "R3", "")
				a.Return(e)
			},
		},
		{
			Name: "loadBE64", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "src_base+0(FP), R3")
				a.LoadBigEndian64(e, "R3", "", "R4")
				e.Columned(width, asmppc64.OperationMove64Bits, "R4, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "loadBE32", Flags: "NOSPLIT", FrameSize: "$0-28",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "src_base+0(FP), R3")
				a.LoadBigEndian32ZeroExtend(e, "R3", "", "R4")
				e.Columned(width, asmppc64.OperationMoveSigned32Bits, "R4, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "loadBE16", Flags: "NOSPLIT", FrameSize: "$0-26",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "src_base+0(FP), R3")
				a.LoadBigEndian16ZeroExtend(e, "R3", "", "R4")
				e.Columned(width, asmppc64.OperationMoveSigned16Bits, "R4, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "storeLE32", Flags: "NOSPLIT", FrameSize: "$0-28",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMoveUnsigned32Bits, "value+24(FP), R4")
				a.StoreLittleEndian32(e, "R4", "R3", "")
				a.Return(e)
			},
		},
		{
			Name: "storeLE16", Flags: "NOSPLIT", FrameSize: "$0-26",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMoveUnsigned16Bits, "value+24(FP), R4")
				a.StoreLittleEndian16(e, "R4", "R3", "")
				a.Return(e)
			},
		},
		{
			Name: "storeBE64", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "value+24(FP), R4")
				a.StoreBigEndian64(e, "R4", "R3", "")
				a.Return(e)
			},
		},
		{
			Name: "storeBE16", Flags: "NOSPLIT", FrameSize: "$0-26",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMoveUnsigned16Bits, "value+24(FP), R4")
				a.StoreBigEndian16(e, "R4", "R3", "")
				a.Return(e)
			},
		},
		{
			Name: "loadLE64Indexed", Flags: "NOSPLIT", FrameSize: "$0-40",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "src_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "index+24(FP), R4")
				a.LoadLittleEndian64(e, "R3", "R4", "R5")
				e.Columned(width, asmppc64.OperationMove64Bits, "R5, ret+32(FP)")
				a.Return(e)
			},
		},
		{
			Name: "storeBE64Indexed", Flags: "NOSPLIT", FrameSize: "$0-40",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "index+24(FP), R4")
				e.Columned(width, asmppc64.OperationMove64Bits, "value+32(FP), R5")
				a.StoreBigEndian64(e, "R5", "R3", "R4")
				a.Return(e)
			},
		},
		{
			Name: "storeBE32", Flags: "NOSPLIT", FrameSize: "$0-28",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMoveUnsigned32Bits, "value+24(FP), R4")
				a.StoreBigEndian32(e, "R4", "R3", "")
				a.Return(e)
			},
		},
		{
			Name: "byteSwap64", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "value+0(FP), R3")
				a.ByteSwap64(e, "R3", "R4", "R5", "R6")
				e.Columned(width, asmppc64.OperationMove64Bits, "R6, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "byteSwap64InPlace", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "value+0(FP), R3")
				a.ByteSwap64(e, "R3", "R4", "R5", "R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "R3, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "byteSwap32", Flags: "NOSPLIT", FrameSize: "$0-12",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMoveUnsigned32Bits, "value+0(FP), R3")
				a.ByteSwap32ZeroExtend(e, "R3", "R4", "R3")
				e.Columned(width, asmppc64.OperationMoveSigned32Bits, "R3, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "byteSwap16", Flags: "NOSPLIT", FrameSize: "$0-10",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMoveUnsigned16Bits, "value+0(FP), R3")
				a.ByteSwap16ZeroExtend(e, "R3", "R4", "R3")
				e.Columned(width, asmppc64.OperationMoveSigned16Bits, "R3, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "addInt32", Flags: "NOSPLIT", FrameSize: "$0-72",
			Emit: emitAddInt32,
		},
		{
			Name: "permuteLUT", Flags: "NOSPLIT", FrameSize: "$0-48",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				var reverseIndices [16]byte
				for index := range reverseIndices {
					reverseIndices[index] = byte(15 - index)
				}
				control, err := a.VectorPermuteControlBytes(reverseIndices)
				if err != nil {
					e.Fail("control bytes: %w", err)
					return
				}
				e.Columned(width, asmppc64.OperationMove64Bits, "src_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+24(FP), R4")
				e.Columned(width, asmppc64.OperationMove64Bits, "$revCtrl<>(SB), R5")
				a.LoadVector128(e, "R3", "", "V0")
				a.LoadVector128(e, "R5", "", "V1")
				e.Columned(width, asmppc64.OperationVectorPermute, "V0, V0, V1, V2")
				a.StoreVector128(e, "V2", "V3", "R4", "")
				a.Return(e)
				e.Blank()
				e.DataBytes("revCtrl<>", "RODATA|NOPTR", a.ByteOrder(), control)
			},
		},
		{
			Name: "shiftWindow", Flags: "NOSPLIT", FrameSize: "$0-72",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "left_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "right_base+24(FP), R4")
				e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+48(FP), R5")
				a.LoadVector128(e, "R3", "", "V0")
				a.LoadVector128(e, "R4", "", "V1")
				a.ShiftConcatBytes(e, "V0", "V1", 5, "V2")
				a.StoreVector128(e, "V2", "V3", "R5", "")
				a.Return(e)
			},
		},
		shiftWindowHandler("shiftWindow1", 1),
		shiftWindowHandler("shiftWindow15", 15),
		{
			Name: "firstMatchBit", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "mask+0(FP), R3")
				a.FirstMatchBit64(e, "R3", "R4", "R5")
				e.Columned(width, asmppc64.OperationMove64Bits, "R5, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "firstMatchZeroByte", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				permBytes, err := a.FirstMatchBytePermuteBytes()
				if err != nil {
					e.Fail("perm bytes: %w", err)
					return
				}
				e.Columned(width, asmppc64.OperationMove64Bits, "haystack_base+0(FP), R3")
				a.LoadVector128(e, "R3", "", "V0")
				e.Columned(width, asmppc64.OperationVectorExclusiveOr, "V1, V1, V1")
				e.Columned(width, asmppc64.OperationVectorCompareEqualByte, "V0, V1, V2")
				if a.ISA() == asmgen_arch_ppc64.ISAPower8 {
					e.Columned(width, asmppc64.OperationMove64Bits, "$vbpermIdx<>(SB), R4")
					a.LoadVector128(e, "R4", "", "V3")
				}
				a.FirstMatchByteVector16(e, "V2", "V3", "V4", "R5")
				e.Columned(width, asmppc64.OperationMove64Bits, "R5, ret+24(FP)")
				a.Return(e)
				if a.ISA() == asmgen_arch_ppc64.ISAPower8 {
					e.Blank()
					e.DataBytes("vbpermIdx<>", "RODATA|NOPTR", a.ByteOrder(), permBytes)
				}
			},
		},
		{
			Name: "dispatchTable", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "index+0(FP), R3")
				a.JumpTable(e, "jt<>", "R3", "R4", "R5")
				e.Blank()
				e.Line("DATA jt<>+0(SB)/8, $·case0<>(SB)")
				e.Line("DATA jt<>+8(SB)/8, $·case1<>(SB)")
				e.Line("GLOBL jt<>(SB), RODATA, $16")
			},
		},
		{
			Name: "case0<>", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				a.LoadImmediate(e, "$111", "R6")
				e.Columned(width, asmppc64.OperationMove64Bits, "R6, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "case1<>", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				a.LoadImmediate(e, "$222", "R6")
				e.Columned(width, asmppc64.OperationMove64Bits, "R6, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "vsxFloat64Ops", Flags: "NOSPLIT", FrameSize: "$0-216",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "a_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "b_base+24(FP), R4")
				e.Columned(width, asmppc64.OperationMove64Bits, "acc_base+48(FP), R5")
				a.LoadVector128Unordered64(e, "R3", "", "V0")
				a.LoadVector128Unordered64(e, "R4", "", "V1")
				a.LoadVector128Unordered64(e, "R5", "", "V2")

				a.EmitXVADDDP(e, "V0", "V1", "V3")
				e.Columned(width, asmppc64.OperationMove64Bits, "outAdd_base+72(FP), R6")
				a.StoreVector128Unordered64(e, "V3", "R6", "")

				a.EmitXVSUBDP(e, "V0", "V1", "V3")
				e.Columned(width, asmppc64.OperationMove64Bits, "outSub_base+96(FP), R6")
				a.StoreVector128Unordered64(e, "V3", "R6", "")

				a.EmitXVMULDP(e, "V0", "V1", "V3")
				e.Columned(width, asmppc64.OperationMove64Bits, "outMul_base+120(FP), R6")
				a.StoreVector128Unordered64(e, "V3", "R6", "")

				a.EmitXVDIVDP(e, "V0", "V1", "V3")
				e.Columned(width, asmppc64.OperationMove64Bits, "outDiv_base+144(FP), R6")
				a.StoreVector128Unordered64(e, "V3", "R6", "")

				a.EmitXVMADDADP(e, "V0", "V1", "V2")
				e.Columned(width, asmppc64.OperationMove64Bits, "outFMA_base+168(FP), R6")
				a.StoreVector128Unordered64(e, "V2", "R6", "")

				a.EmitXVSQRTDP(e, "V0", "V3")
				e.Columned(width, asmppc64.OperationMove64Bits, "outSqrt_base+192(FP), R6")
				a.StoreVector128Unordered64(e, "V3", "R6", "")

				a.Return(e)
			},
		},
		{
			Name: "vsxFloat32Ops", Flags: "NOSPLIT", FrameSize: "$0-168",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
				e.Columned(width, asmppc64.OperationMove64Bits, "a_base+0(FP), R3")
				e.Columned(width, asmppc64.OperationMove64Bits, "b_base+24(FP), R4")
				e.Columned(width, asmppc64.OperationMove64Bits, "acc_base+48(FP), R5")
				a.LoadVector128(e, "R3", "", "V0")
				a.LoadVector128(e, "R4", "", "V1")
				a.LoadVector128(e, "R5", "", "V2")

				a.EmitXVADDSP(e, "V0", "V1", "V3")
				e.Columned(width, asmppc64.OperationMove64Bits, "outAdd_base+72(FP), R6")
				a.StoreVector128(e, "V3", "V4", "R6", "")

				a.EmitXVMULSP(e, "V0", "V1", "V3")
				e.Columned(width, asmppc64.OperationMove64Bits, "outMul_base+96(FP), R6")
				a.StoreVector128(e, "V3", "V4", "R6", "")

				a.EmitXVMADDASP(e, "V0", "V1", "V2")
				e.Columned(width, asmppc64.OperationMove64Bits, "outFMA_base+120(FP), R6")
				a.StoreVector128(e, "V2", "V4", "R6", "")

				a.EmitXVSQRTSP(e, "V0", "V3")
				e.Columned(width, asmppc64.OperationMove64Bits, "outSqrt_base+144(FP), R6")
				a.StoreVector128(e, "V3", "V4", "R6", "")

				a.Return(e)
			},
		},
	}
}

func shiftWindowHandler(name string, shiftBytes int) asmgen.HandlerDefinition[*asmgen_arch_ppc64.PPC64Arch] {
	const width = 8
	return asmgen.HandlerDefinition[*asmgen_arch_ppc64.PPC64Arch]{
		Name: name, Flags: "NOSPLIT", FrameSize: "$0-72",
		Emit: func(e *asmgen.Emitter, a *asmgen_arch_ppc64.PPC64Arch) {
			e.Columned(width, asmppc64.OperationMove64Bits, "left_base+0(FP), R3")
			e.Columned(width, asmppc64.OperationMove64Bits, "right_base+24(FP), R4")
			e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+48(FP), R5")
			a.LoadVector128(e, "R3", "", "V0")
			a.LoadVector128(e, "R4", "", "V1")
			a.ShiftConcatBytes(e, "V0", "V1", shiftBytes, "V2")
			a.StoreVector128(e, "V2", "V3", "R5", "")
			a.Return(e)
		},
	}
}
