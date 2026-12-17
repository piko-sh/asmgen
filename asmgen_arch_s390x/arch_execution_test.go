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

package asmgen_arch_s390x_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_s390x"
	"piko.sh/asmgen/asms390x"
)

const (
	s390xCommonProgram = `package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"os"
)

func loadLE64(src []byte) uint64
func loadLE32ZeroDirty(src []byte) uint64
func loadLE32Sign(src []byte) int64
func loadLE16ZeroDirty(src []byte) uint64
func loadLE16Sign(src []byte) int64
func storeLE64(dst []byte, value uint64)
func storeLE32(dst []byte, value uint32)
func storeLE16(dst []byte, value uint16)
func byteSwap64(value uint64) uint64
func byteSwap32ZeroDirty(value uint64) uint64
func byteSwap16ZeroDirty(value uint64) uint64
func clz64(value uint64) int64
func ctz64(value uint64) int64
func popCount64(value uint64) int64
func isOrderedFloat(a, b float64) bool
func vrSpillRoundTrip(a, b int64) int64
func stackSpillRoundTrip(a, b int64) int64
func dispatchTable(index int64) int64
func addInt32(dst, a, b []int32)
func permuteReverse(src, dst []byte)
func addVecLE32(aLE, bLE, dstLE []byte)
func addVecLE16(aLE, bLE, dstLE []byte)
func addVecLE64(aLE, bLE, dstLE []byte)
func vxFloat64Ops(a, b, acc, outAdd, outSub, outMul, outDiv, outFMA, outSqrt []float64)
`
	s390xZ14Decl = `func vxeFloat32Ops(a, b, acc, outAdd, outSub, outMul, outDiv, outFMA, outFMS, outSqrt []float32)
`
	s390xCommonMain = `var failures int

func check(name string, got, want any) {
	if fmt.Sprint(got) != fmt.Sprint(want) {
		failures++
		fmt.Printf("FAIL %s: got %v, want %v\n", name, got, want)
	}
}

func runCommon() {
	wire := []byte{0xfe, 0xff, 0x03, 0x80, 0x05, 0x06, 0x07, 0x08}
	check("loadLE64", loadLE64(wire), binary.LittleEndian.Uint64(wire))
	check("loadLE32ZeroDirty", loadLE32ZeroDirty(wire), uint64(binary.LittleEndian.Uint32(wire)))
	check("loadLE32Sign", loadLE32Sign(wire), int64(int32(binary.LittleEndian.Uint32(wire))))
	check("loadLE16ZeroDirty", loadLE16ZeroDirty(wire), uint64(binary.LittleEndian.Uint16(wire)))
	check("loadLE16Sign", loadLE16Sign(wire), int64(int16(binary.LittleEndian.Uint16(wire))))

	out := make([]byte, 8)
	storeLE64(out, 0x1122334455667788)
	check("storeLE64", binary.LittleEndian.Uint64(out), uint64(0x1122334455667788))
	storeLE32(out, 0xaabbccdd)
	check("storeLE32", binary.LittleEndian.Uint32(out[:4]), uint32(0xaabbccdd))
	storeLE16(out, 0xbeef)
	check("storeLE16", binary.LittleEndian.Uint16(out[:2]), uint16(0xbeef))

	check("byteSwap64", byteSwap64(0x0123456789abcdef), bits.ReverseBytes64(0x0123456789abcdef))
	check("byteSwap32ZeroDirty", byteSwap32ZeroDirty(0xdeadbeef12345678), uint64(bits.ReverseBytes32(0x12345678)))
	check("byteSwap16ZeroDirty", byteSwap16ZeroDirty(0xdeadbeef12345678), uint64(bits.ReverseBytes16(0x5678)))

	for _, v := range []uint64{0, 1, 2, 8, 1 << 31, 1 << 63, 0x0123456789abcdef, ^uint64(0)} {
		check(fmt.Sprintf("clz64(%#x)", v), clz64(v), int64(bits.LeadingZeros64(v)))
		check(fmt.Sprintf("ctz64(%#x)", v), ctz64(v), int64(bits.TrailingZeros64(v)))
		check(fmt.Sprintf("popCount64(%#x)", v), popCount64(v), int64(bits.OnesCount64(v)))
	}

	check("isOrderedFloat(1,2)", isOrderedFloat(1.0, 2.0), true)
	check("isOrderedFloat(2,1)", isOrderedFloat(2.0, 1.0), true)
	check("isOrderedFloat(1,1)", isOrderedFloat(1.0, 1.0), true)
	check("isOrderedFloat(NaN,1)", isOrderedFloat(math.NaN(), 1.0), false)
	check("isOrderedFloat(1,NaN)", isOrderedFloat(1.0, math.NaN()), false)

	check("vrSpillRoundTrip", vrSpillRoundTrip(0x1111222233334444, 0x5555666677778888), int64(0x1111222233334444+0x5555666677778888))
	check("stackSpillRoundTrip", stackSpillRoundTrip(12345, 67890), int64(12345+67890))
	check("dispatchTable(0)", dispatchTable(0), int64(111))
	check("dispatchTable(1)", dispatchTable(1), int64(222))

	a32 := []int32{1, -2, 300, 4000, 5, 6, 7, 8}
	b32 := []int32{10, 20, -30, 40, 50, 60, 70, 80}
	dst32 := make([]int32, len(a32))
	addInt32(dst32, a32, b32)
	for i := range a32 {
		check(fmt.Sprintf("addInt32[%d]", i), dst32[i], a32[i]+b32[i])
	}

	in16 := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	out16 := make([]byte, 16)
	permuteReverse(in16, out16)
	for i := range 16 {
		check(fmt.Sprintf("permuteReverse[%d]", i), out16[i], byte(15-i))
	}

	aLE32, bLE32, dLE32 := make([]byte, 16), make([]byte, 16), make([]byte, 16)
	for i := range 4 {
		binary.LittleEndian.PutUint32(aLE32[i*4:], uint32(1000*(i+1)))
		binary.LittleEndian.PutUint32(bLE32[i*4:], uint32(250*(i+1)))
	}
	addVecLE32(aLE32, bLE32, dLE32)
	for i := range 4 {
		check(fmt.Sprintf("addVecLE32[%d]", i), binary.LittleEndian.Uint32(dLE32[i*4:]), uint32(1250*(i+1)))
	}

	aLE16, bLE16, dLE16 := make([]byte, 16), make([]byte, 16), make([]byte, 16)
	for i := range 8 {
		binary.LittleEndian.PutUint16(aLE16[i*2:], uint16(300*(i+1)))
		binary.LittleEndian.PutUint16(bLE16[i*2:], uint16(15*(i+1)))
	}
	addVecLE16(aLE16, bLE16, dLE16)
	for i := range 8 {
		check(fmt.Sprintf("addVecLE16[%d]", i), binary.LittleEndian.Uint16(dLE16[i*2:]), uint16(315*(i+1)))
	}

	aLE64, bLE64, dLE64 := make([]byte, 16), make([]byte, 16), make([]byte, 16)
	binary.LittleEndian.PutUint64(aLE64[0:], 0x0000000100000002)
	binary.LittleEndian.PutUint64(aLE64[8:], 0x0000000300000004)
	binary.LittleEndian.PutUint64(bLE64[0:], 0x0000001000000020)
	binary.LittleEndian.PutUint64(bLE64[8:], 0x0000003000000040)
	addVecLE64(aLE64, bLE64, dLE64)
	check("addVecLE64[0]", binary.LittleEndian.Uint64(dLE64[0:]), uint64(0x0000001100000022))
	check("addVecLE64[1]", binary.LittleEndian.Uint64(dLE64[8:]), uint64(0x0000003300000044))

	fa := []float64{4.0, 9.0}
	fb := []float64{2.0, 3.0}
	facc := []float64{10.0, 20.0}
	oAdd, oSub, oMul, oDiv, oFMA, oSqrt := make([]float64, 2), make([]float64, 2), make([]float64, 2), make([]float64, 2), make([]float64, 2), make([]float64, 2)
	vxFloat64Ops(fa, fb, facc, oAdd, oSub, oMul, oDiv, oFMA, oSqrt)
	check("vfadb", oAdd, []float64{6.0, 12.0})
	check("vfsdb", oSub, []float64{2.0, 6.0})
	check("vfmdb", oMul, []float64{8.0, 27.0})
	check("vfddb", oDiv, []float64{2.0, 3.0})
	check("vfmadb", oFMA, []float64{18.0, 47.0})
	check("vfsqdb", oSqrt, []float64{2.0, 3.0})
}
`
	s390xZ13Main = `func main() {
	runCommon()
	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("PASS")
}
`
	s390xZ14Main = `func main() {
	runCommon()
	sa := []float32{4.0, 9.0, 16.0, 25.0}
	sb := []float32{2.0, 3.0, 4.0, 5.0}
	sacc := []float32{10.0, 20.0, 30.0, 40.0}
	oAdd, oSub, oMul, oDiv, oFMA, oFMS, oSqrt := make([]float32, 4), make([]float32, 4), make([]float32, 4), make([]float32, 4), make([]float32, 4), make([]float32, 4), make([]float32, 4)
	vxeFloat32Ops(sa, sb, sacc, oAdd, oSub, oMul, oDiv, oFMA, oFMS, oSqrt)
	check("vfasb", oAdd, []float32{6.0, 12.0, 20.0, 30.0})
	check("vfssb", oSub, []float32{2.0, 6.0, 12.0, 20.0})
	check("vfmsb", oMul, []float32{8.0, 27.0, 64.0, 125.0})
	check("vfdsb", oDiv, []float32{2.0, 3.0, 4.0, 5.0})
	check("vfmasb", oFMA, []float32{18.0, 47.0, 94.0, 165.0})
	check("vfmssb", oFMS, []float32{-2.0, 7.0, 34.0, 85.0})
	check("vfsqsb", oSqrt, []float32{2.0, 3.0, 4.0, 5.0})
	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("PASS")
}
`
)

func TestGeneratedS390XKernelsExecuteUnderQEMU(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("cross-compiles and runs s390x binaries under QEMU")
	}
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	qemuBinary, err := exec.LookPath("qemu-s390x-static")
	if err != nil {
		t.Skip("qemu-s390x-static not found in PATH")
	}

	targets := []struct {
		adapter    *asmgen_arch_s390x.S390XArch
		name       string
		cpuFlag    string
		includeZ14 bool
	}{
		{
			name:       "z13_vx",
			cpuFlag:    "qemu,vx=on,vxeh=off,vxeh2=off",
			includeZ14: false,
			adapter:    asmgen_arch_s390x.New(),
		},
		{
			name:       "z14_vxe",
			cpuFlag:    "qemu,vx=on,vxeh=on,vxeh2=off",
			includeZ14: true,
			adapter:    asmgen_arch_s390x.New(asmgen_arch_s390x.WithFeatureLevel(asmgen_arch_s390x.FeatureZ14VXE)),
		},
		{
			name:       "z15_vxe2",
			cpuFlag:    "qemu,vx=on,vxeh=on,vxeh2=on",
			includeZ14: true,
			adapter:    asmgen_arch_s390x.New(asmgen_arch_s390x.WithFeatureLevel(asmgen_arch_s390x.FeatureZ15VXE2)),
		},
	}

	for _, target := range targets {
		t.Run(target.name, func(t *testing.T) {
			t.Parallel()
			handlers := s390xExecutionHandlers(target.includeZ14)
			files := asmgen.NewMemoryFileSystem()
			group := asmgen.FileGroup[*asmgen_arch_s390x.S390XArch]{
				BaseName:  "probe",
				OutputDir: ".",
				Includes:  []string{"textflag.h"},
				Handlers:  handlers,
			}
			require.NoError(t, asmgen.GenerateFiles(t.Context(),
				files,
				[]*asmgen_arch_s390x.S390XArch{target.adapter},
				[]asmgen.FileGroup[*asmgen_arch_s390x.S390XArch]{group},
				nil,
				nil,
			))
			assembly, ok := files.File("probe_s390x.s")
			require.True(t, ok)

			mainSource := s390xCommonProgram + s390xCommonMain + s390xZ13Main
			if target.includeZ14 {
				mainSource = s390xCommonProgram + s390xZ14Decl + s390xCommonMain + s390xZ14Main
			}

			directory := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(directory, "main.go"), []byte(mainSource), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(directory, "probe_s390x.s"), assembly, 0o600))

			binaryPath := filepath.Join(directory, "probe.bin")
			build := exec.CommandContext(t.Context(), goBinary, "build", "-buildvcs=false", "-o", binaryPath, ".")
			build.Dir = directory
			build.Env = append(os.Environ(), "CGO_ENABLED=0", "GOWORK=off", "GOOS=linux", "GOARCH=s390x")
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

func s390xExecutionHandlers(includeZ14 bool) []asmgen.HandlerDefinition[*asmgen_arch_s390x.S390XArch] {
	const width = 8
	handlers := []asmgen.HandlerDefinition[*asmgen_arch_s390x.S390XArch]{
		{
			Name: "loadLE64", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "src_base+0(FP), R2")
				a.LoadLittleEndian64(e, "(R2)", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "loadLE32ZeroDirty", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "src_base+0(FP), R2")
				a.LoadImmediate(e, "$-1", "R3")
				a.LoadLittleEndian32ZeroExtend(e, "(R2)", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "loadLE32Sign", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "src_base+0(FP), R2")
				a.LoadLittleEndian32SignExtend(e, "(R2)", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "loadLE16ZeroDirty", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "src_base+0(FP), R2")
				a.LoadImmediate(e, "$-1", "R3")
				a.LoadLittleEndian16ZeroExtend(e, "(R2)", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "loadLE16Sign", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "src_base+0(FP), R2")
				a.LoadLittleEndian16SignExtend(e, "(R2)", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+24(FP)")
				a.Return(e)
			},
		},
		{
			Name: "storeLE64", Flags: "NOSPLIT", FrameSize: "$0-32",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "dst_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "value+24(FP), R3")
				a.StoreLittleEndian64(e, "R3", "(R2)")
				a.Return(e)
			},
		},
		{
			Name: "storeLE32", Flags: "NOSPLIT", FrameSize: "$0-28",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "dst_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMoveUnsigned32Bits, "value+24(FP), R3")
				a.StoreLittleEndian32(e, "R3", "(R2)")
				a.Return(e)
			},
		},
		{
			Name: "storeLE16", Flags: "NOSPLIT", FrameSize: "$0-26",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "dst_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMoveUnsigned16Bits, "value+24(FP), R3")
				a.StoreLittleEndian16(e, "R3", "(R2)")
				a.Return(e)
			},
		},
		{
			Name: "byteSwap64", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "value+0(FP), R2")
				a.ByteSwap64(e, "R2", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "byteSwap32ZeroDirty", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "value+0(FP), R2")
				a.LoadImmediate(e, "$-1", "R3")
				a.ByteSwap32ZeroExtend(e, "R2", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "byteSwap16ZeroDirty", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "value+0(FP), R2")
				a.LoadImmediate(e, "$-1", "R3")
				a.ByteSwap16ZeroExtend(e, "R2", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "clz64", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "value+0(FP), R2")
				a.CountLeadingZeros64(e, "R2", "R4")
				e.Columned(width, asms390x.OperationMove64Bits, "R4, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "ctz64", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "value+0(FP), R2")
				a.CountTrailingZeros64(e, "R2", "R6", "R4")
				e.Columned(width, asms390x.OperationMove64Bits, "R4, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "popCount64", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "value+0(FP), R2")
				a.PopulationCount64(e, "R2", "R4", "R3")
				e.Columned(width, asms390x.OperationMove64Bits, "R3, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "isOrderedFloat", Flags: "NOSPLIT", FrameSize: "$0-17",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationFloatMove64Bits, "a+0(FP), F0")
				e.Columned(width, asms390x.OperationFloatMove64Bits, "b+8(FP), F1")
				e.Columned(width, asms390x.OperationFloatCompareUnordered, "F0, F1")
				a.BranchIf(e, asmgen_arch_s390x.ConditionOrdered, "ordered")
				a.LoadImmediate(e, "$0", "R2")
				e.Columned(width, asms390x.OperationMoveSigned8Bits, "R2, ret+16(FP)")
				a.Return(e)
				e.Label("ordered")
				a.LoadImmediate(e, "$1", "R2")
				e.Columned(width, asms390x.OperationMoveSigned8Bits, "R2, ret+16(FP)")
				a.Return(e)
			},
		},
		{
			Name: "vrSpillRoundTrip", Flags: "NOSPLIT", FrameSize: "$0-24",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "a+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "b+8(FP), R3")
				a.SpillToVectorRegister(e, "R2", "V16", 0)
				a.SpillToVectorRegister(e, "R3", "V16", 1)
				a.LoadImmediate(e, "$0", "R2")
				a.LoadImmediate(e, "$0", "R3")
				a.RestoreFromVectorRegister(e, "V16", 0, "R4")
				a.RestoreFromVectorRegister(e, "V16", 1, "R5")
				e.Columned(width, asms390x.OperationAdd64Bits, "R4, R5, R6")
				e.Columned(width, asms390x.OperationMove64Bits, "R6, ret+16(FP)")
				a.Return(e)
			},
		},
		{
			Name: "stackSpillRoundTrip", Flags: "NOSPLIT", FrameSize: "$16-24",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				frame, err := asmgen_arch_s390x.NewSpillFrame(8)
				if err != nil {
					e.Fail("spill frame: %w", err)
					return
				}
				if _, err = frame.Allocate("first"); err != nil {
					e.Fail("alloc first: %w", err)
					return
				}
				if _, err = frame.Allocate("second"); err != nil {
					e.Fail("alloc second: %w", err)
					return
				}
				if frame.LocalsSize() != 16 {
					e.Fail("spill frame needs %d bytes of locals, TEXT declares 16", frame.LocalsSize())
					return
				}
				e.Columned(width, asms390x.OperationMove64Bits, "a+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "b+8(FP), R3")
				frame.Store(e, "R2", "first")
				frame.Store(e, "R3", "second")
				a.LoadImmediate(e, "$0", "R2")
				a.LoadImmediate(e, "$0", "R3")
				frame.Load(e, "first", "R4")
				frame.Load(e, "second", "R5")
				e.Columned(width, asms390x.OperationAdd64Bits, "R4, R5, R6")
				e.Columned(width, asms390x.OperationMove64Bits, "R6, ret+16(FP)")
				a.Return(e)
			},
		},
		{
			Name: "dispatchTable", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "index+0(FP), R2")
				a.JumpTable(e, "jt<>", "R2", "R3", "R4")
				e.Blank()
				e.Line("DATA jt<>+0(SB)/8, $·case0<>(SB)")
				e.Line("DATA jt<>+8(SB)/8, $·case1<>(SB)")
				e.Line("GLOBL jt<>(SB), RODATA, $16")
			},
		},
		{
			Name: "case0<>", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				a.LoadImmediate(e, "$111", "R5")
				e.Columned(width, asms390x.OperationMove64Bits, "R5, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "case1<>", Flags: "NOSPLIT", FrameSize: "$0-16",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				a.LoadImmediate(e, "$222", "R5")
				e.Columned(width, asms390x.OperationMove64Bits, "R5, ret+8(FP)")
				a.Return(e)
			},
		},
		{
			Name: "addInt32", Flags: "NOSPLIT", FrameSize: "$0-72",
			Emit: emitAddInt32,
		},
		{
			Name: "permuteReverse", Flags: "NOSPLIT", FrameSize: "$0-48",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "src_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "dst_base+24(FP), R3")
				e.Columned(width, asms390x.OperationMove64Bits, "$revTbl<>(SB), R4")
				e.Columned(width, asms390x.OperationVectorLoad, "(R2), V16")
				e.Columned(width, asms390x.OperationVectorLoad, "(R4), V17")
				e.Columned(width, asms390x.OperationVectorPermute, "V16, V16, V17, V18")
				e.Columned(width, asms390x.OperationVectorStore, "V18, (R3)")
				a.Return(e)
				e.Blank()
				e.DataBytes("revTbl<>", "RODATA|NOPTR", asmgen.BigEndian, asmgen_arch_s390x.PermuteReverse16Bytes())
			},
		},
		{
			Name: "addVecLE32", Flags: "NOSPLIT", FrameSize: "$0-72",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "aLE_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "bLE_base+24(FP), R3")
				e.Columned(width, asms390x.OperationMove64Bits, "dstLE_base+48(FP), R4")
				if a.FeatureLevel() < asmgen_arch_s390x.FeatureZ15VXE2 {
					e.Columned(width, asms390x.OperationMove64Bits, "$swap32<>(SB), R5")
					e.Columned(width, asms390x.OperationVectorLoad, "(R5), V20")
				}
				a.LoadVectorLittleEndian32(e, 0, "R2", "", "V20", "V16")
				a.LoadVectorLittleEndian32(e, 0, "R3", "", "V20", "V17")
				e.Columned(width, asms390x.OperationVectorAddWord, "V16, V17, V18")
				a.StoreVectorLittleEndian32(e, "V18", "V20", "V19", 0, "R4", "")
				a.Return(e)
				if a.FeatureLevel() < asmgen_arch_s390x.FeatureZ15VXE2 {
					e.Blank()
					e.DataBytes("swap32<>", "RODATA|NOPTR", asmgen.BigEndian, asmgen_arch_s390x.PermuteSwap32x4Bytes())
				}
			},
		},
		{
			Name: "addVecLE16", Flags: "NOSPLIT", FrameSize: "$0-72",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "aLE_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "bLE_base+24(FP), R3")
				e.Columned(width, asms390x.OperationMove64Bits, "dstLE_base+48(FP), R4")
				if a.FeatureLevel() < asmgen_arch_s390x.FeatureZ15VXE2 {
					e.Columned(width, asms390x.OperationMove64Bits, "$swap16<>(SB), R5")
					e.Columned(width, asms390x.OperationVectorLoad, "(R5), V20")
				}
				a.LoadVectorLittleEndian16(e, 0, "R2", "", "V20", "V16")
				a.LoadVectorLittleEndian16(e, 0, "R3", "", "V20", "V17")
				e.Columned(width, asms390x.OperationVectorAddHalfword, "V16, V17, V18")
				a.StoreVectorLittleEndian16(e, "V18", "V20", "V19", 0, "R4", "")
				a.Return(e)
				if a.FeatureLevel() < asmgen_arch_s390x.FeatureZ15VXE2 {
					e.Blank()
					e.DataBytes("swap16<>", "RODATA|NOPTR", asmgen.BigEndian, asmgen_arch_s390x.PermuteSwap16x8Bytes())
				}
			},
		},
		{
			Name: "addVecLE64", Flags: "NOSPLIT", FrameSize: "$0-72",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "aLE_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "bLE_base+24(FP), R3")
				e.Columned(width, asms390x.OperationMove64Bits, "dstLE_base+48(FP), R4")
				if a.FeatureLevel() < asmgen_arch_s390x.FeatureZ15VXE2 {
					e.Columned(width, asms390x.OperationMove64Bits, "$swap64<>(SB), R5")
					e.Columned(width, asms390x.OperationVectorLoad, "(R5), V20")
				}
				a.LoadVectorLittleEndian64(e, 0, "R2", "", "V20", "V16")
				a.LoadVectorLittleEndian64(e, 0, "R3", "", "V20", "V17")
				e.Columned(width, asms390x.OperationVectorAddDoubleword, "V16, V17, V18")
				a.StoreVectorLittleEndian64(e, "V18", "V20", "V19", 0, "R4", "")
				a.Return(e)
				if a.FeatureLevel() < asmgen_arch_s390x.FeatureZ15VXE2 {
					e.Blank()
					e.DataBytes("swap64<>", "RODATA|NOPTR", asmgen.BigEndian, asmgen_arch_s390x.PermuteSwap64x2Bytes())
				}
			},
		},
		{
			Name: "vxFloat64Ops", Flags: "NOSPLIT", FrameSize: "$0-216",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "a_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "b_base+24(FP), R3")
				e.Columned(width, asms390x.OperationMove64Bits, "acc_base+48(FP), R4")
				e.Columned(width, asms390x.OperationVectorLoad, "(R2), V16")
				e.Columned(width, asms390x.OperationVectorLoad, "(R3), V17")
				e.Columned(width, asms390x.OperationVectorLoad, "(R4), V18")

				e.Columned(width, asms390x.OperationVectorFloatAddDoubleword, "V16, V17, V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outAdd_base+72(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				e.Columned(width, asms390x.OperationVectorFloatSubtractDoubleword, "V17, V16, V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outSub_base+96(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				e.Columned(width, asms390x.OperationVectorFloatMultiplyDoubleword, "V16, V17, V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outMul_base+120(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				e.Columned(width, asms390x.OperationVectorFloatDivideDoubleword, "V17, V16, V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outDiv_base+144(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				e.Columned(width, asms390x.OperationVectorFloatMultiplyAddDoubleword, "V16, V17, V18, V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outFMA_base+168(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				e.Columned(width, asms390x.OperationVectorFloatSquareRootDoubleword, "V16, V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outSqrt_base+192(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				a.Return(e)
			},
		},
	}

	if includeZ14 {
		handlers = append(handlers, asmgen.HandlerDefinition[*asmgen_arch_s390x.S390XArch]{
			Name: "vxeFloat32Ops", Flags: "NOSPLIT", FrameSize: "$0-240",
			Emit: func(e *asmgen.Emitter, a *asmgen_arch_s390x.S390XArch) {
				e.Columned(width, asms390x.OperationMove64Bits, "a_base+0(FP), R2")
				e.Columned(width, asms390x.OperationMove64Bits, "b_base+24(FP), R3")
				e.Columned(width, asms390x.OperationMove64Bits, "acc_base+48(FP), R4")
				e.Columned(width, asms390x.OperationVectorLoad, "(R2), V16")
				e.Columned(width, asms390x.OperationVectorLoad, "(R3), V17")
				e.Columned(width, asms390x.OperationVectorLoad, "(R4), V18")

				a.EmitVFASB(e, "V16", "V17", "V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outAdd_base+72(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				a.EmitVFSSB(e, "V17", "V16", "V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outSub_base+96(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				a.EmitVFMSB(e, "V16", "V17", "V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outMul_base+120(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				a.EmitVFDSB(e, "V17", "V16", "V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outDiv_base+144(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				a.EmitVFMASB(e, "V16", "V17", "V18", "V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outFMA_base+168(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				a.EmitVFMSSB(e, "V16", "V17", "V18", "V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outFMS_base+192(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				a.EmitVFSQSB(e, "V16", "V19")
				e.Columned(width, asms390x.OperationMove64Bits, "outSqrt_base+216(FP), R5")
				e.Columned(width, asms390x.OperationVectorStore, "V19, (R5)")

				a.Return(e)
			},
		})
	}
	return handlers
}
