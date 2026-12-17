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

package asmgen_arch_wasm_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_wasm"
	"piko.sh/asmgen/asmwasm"
)

const (
	executionProgram = `package main

import (
	"fmt"
	"math"
	"math/bits"
	"os"
)

func divideSigned(a, b int64) (q int64, ok bool)
func remainderSigned(a, b int64) (r int64, ok bool)
func divideUnsigned(a, b uint64) (q uint64, ok bool)
func remainderUnsigned(a, b uint64) (r uint64, ok bool)
func widenInt8(v int8) int64
func widenInt16(v int16) int64
func widenWord16(v uint16) int64
func signExtend8(v int64) int64
func rotateLeft(v, n int64) int64
func copySign(x, y float64) float64
func floatBits(x float64) uint64
func nearest(x float64) float64
func dot(a, b []float64) float64

var failures int

func check(name string, got, want any) {
	if fmt.Sprint(got) != fmt.Sprint(want) {
		failures++
		fmt.Printf("FAIL %s: got %v, want %v\n", name, got, want)
	}
}

func main() {
	signed := [][2]int64{{7, 2}, {-7, 2}, {7, -2}, {math.MinInt64, -1}, {math.MinInt64, 1}, {5, 0}, {0, -1}, {math.MaxInt64, -1}}
	for _, pair := range signed {
		a, b := pair[0], pair[1]
		q, ok := divideSigned(a, b)
		r, rok := remainderSigned(a, b)
		if b == 0 {
			check(fmt.Sprint("divideSigned zero ", a), ok, false)
			check(fmt.Sprint("remainderSigned zero ", a), rok, false)
			continue
		}
		check(fmt.Sprint("divideSigned ", a, b), [2]any{q, ok}, [2]any{a / b, true})
		check(fmt.Sprint("remainderSigned ", a, b), [2]any{r, rok}, [2]any{a % b, true})
	}
	unsigned := [][2]uint64{{7, 2}, {math.MaxUint64, 3}, {1 << 63, math.MaxUint64}, {9, 0}}
	for _, pair := range unsigned {
		a, b := pair[0], pair[1]
		q, ok := divideUnsigned(a, b)
		r, rok := remainderUnsigned(a, b)
		if b == 0 {
			check(fmt.Sprint("divideUnsigned zero ", a), [2]bool{ok, rok}, [2]bool{false, false})
			continue
		}
		check(fmt.Sprint("divideUnsigned ", a, b), [2]any{q, ok}, [2]any{a / b, true})
		check(fmt.Sprint("remainderUnsigned ", a, b), [2]any{r, rok}, [2]any{a % b, true})
	}
	for _, v := range []int8{-128, -1, 0, 1, 127} {
		check(fmt.Sprint("widenInt8 ", v), widenInt8(v), int64(v))
	}
	for _, v := range []int16{-32768, -1, 0, 32767} {
		check(fmt.Sprint("widenInt16 ", v), widenInt16(v), int64(v))
	}
	for _, v := range []uint16{0, 1, 0x8000, 0xffff} {
		check(fmt.Sprint("widenWord16 ", v), widenWord16(v), int64(v))
	}
	for _, v := range []int64{0x7f, 0x80, 0x1ff, -1} {
		check(fmt.Sprint("signExtend8 ", v), signExtend8(v), int64(int8(v)))
	}
	for _, n := range []int64{0, 1, 63, 64, 65} {
		check(fmt.Sprint("rotateLeft ", n), rotateLeft(0x0123456789abcdef, n), int64(bits.RotateLeft64(0x0123456789abcdef, int(n%64))))
	}
	for _, pair := range [][2]float64{{2.5, -1}, {-2.5, 3}, {1, math.Copysign(0, -1)}} {
		check(fmt.Sprint("copySign ", pair), copySign(pair[0], pair[1]), math.Copysign(pair[0], pair[1]))
	}
	check("floatBits", floatBits(-1.5), math.Float64bits(-1.5))
	for _, x := range []float64{0.5, 1.5, 2.5, -2.5} {
		check(fmt.Sprint("nearest ", x), nearest(x), math.RoundToEven(x))
	}
	for length := range 9 {
		a := make([]float64, length)
		b := make([]float64, length)
		want := 0.0
		for index := range length {
			a[index], b[index] = float64(index+1), float64(2*index+1)
			want += a[index] * b[index]
		}
		check(fmt.Sprint("dot ", length), dot(a, b), want)
	}
	if failures > 0 {
		os.Exit(1)
	}
	fmt.Println("PASS")
}
`
)

type kernel struct {
	emit      func(body *asmgen_arch_wasm.Body, signature asmgen.Signature)
	name      string
	arguments []asmgen.Parameter
	results   []asmgen.Parameter
}

func TestGeneratedModulesRunInAWasmEngine(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("builds and runs a wasm module")
	}
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	nodeBinary, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found in PATH; it runs the js/wasm module")
	}

	files := asmgen.NewMemoryFileSystem()
	group := asmgen.FileGroup[asmgen.ArchitecturePort]{
		BaseName:  "probe",
		OutputDir: ".",
		Includes:  []string{"textflag.h"},
		Handlers:  executionHandlers(),
	}
	require.NoError(t, asmgen.GenerateFiles(t.Context(), files, []asmgen.ArchitecturePort{asmgen_arch_wasm.New()},
		[]asmgen.FileGroup[asmgen.ArchitecturePort]{group}, nil, nil))
	assembly, ok := files.File("probe_wasm.s")
	require.True(t, ok)
	require.Contains(t, string(assembly), "\n//go:build wasm\n")

	directory := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "main.go"), []byte(executionProgram), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "probe_wasm.s"), assembly, 0o600))

	build := exec.CommandContext(t.Context(), goBinary, "build", "-buildvcs=false", "-o", "probe.wasm", ".")
	build.Dir = directory
	build.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "GOWORK=off")
	output, err := build.CombinedOutput()
	require.NoErrorf(t, err, "building the module failed:\n%s\n%s", output, assembly)

	rootOutput, err := exec.CommandContext(t.Context(), goBinary, "env", "GOROOT").Output()
	require.NoError(t, err)
	runner := filepath.Join(strings.TrimSpace(string(rootOutput)), "lib", "wasm", "wasm_exec_node.js")
	run := exec.CommandContext(t.Context(), nodeBinary, runner, filepath.Join(directory, "probe.wasm"))
	run.Dir = directory
	output, err = run.CombinedOutput()
	require.NoErrorf(t, err, "running the module failed:\n%s", output)
	require.Equal(t, "PASS\n", string(output))
}

func executionHandlers() []asmgen.HandlerDefinition[asmgen.ArchitecturePort] {
	word := func(name string) asmgen.Parameter { return asmgen.Parameter{Name: name, Kind: asmgen.ParameterWord} }
	float := func(name string) asmgen.Parameter { return asmgen.Parameter{Name: name, Kind: asmgen.ParameterFloat64} }
	flag := asmgen.Parameter{Name: "ok", Kind: asmgen.ParameterByte}
	division := func(name string, result string, divide func(body *asmgen_arch_wasm.Body)) kernel {
		return kernel{
			name: name, arguments: []asmgen.Parameter{word("a"), word("b")}, results: []asmgen.Parameter{word(result), flag},
			emit: func(body *asmgen_arch_wasm.Body, signature asmgen.Signature) {
				loadLocal(body, signature, "a", "R0")
				loadLocal(body, signature, "b", "R1")
				body.Op(asmwasm.I64Const, "$0")
				body.Op(asmwasm.Set, "R2")
				body.Op(asmwasm.I64Const, "$0")
				body.Op(asmwasm.Set, "R3")
				body.Block("zero", func() {
					divide(body)
					body.Op(asmwasm.Set, "R2")
					body.Op(asmwasm.I64Const, "$1")
					body.Op(asmwasm.Set, "R3")
				})
				body.StoreResult(signature, result, func() { body.Op(asmwasm.Get, "R2") })
				body.StoreResult(signature, "ok", func() {
					body.Op(asmwasm.Get, "R3")
					body.Op(asmwasm.I32WrapI64)
				})
			},
		}
	}
	unary := func(name string, argument asmgen.Parameter, result asmgen.Parameter, operations ...string) kernel {
		return kernel{
			name: name, arguments: []asmgen.Parameter{argument}, results: []asmgen.Parameter{result},
			emit: func(body *asmgen_arch_wasm.Body, signature asmgen.Signature) {
				body.StoreResult(signature, result.Name, func() {
					body.LoadArgument(signature, argument.Name)
					for _, operation := range operations {
						body.Op(operation)
					}
				})
			},
		}
	}
	binary := func(name string, first asmgen.Parameter, second asmgen.Parameter, operation string) kernel {
		return kernel{
			name: name, arguments: []asmgen.Parameter{first, second}, results: []asmgen.Parameter{{Name: "ret", Kind: first.Kind}},
			emit: func(body *asmgen_arch_wasm.Body, signature asmgen.Signature) {
				body.StoreResult(signature, "ret", func() {
					body.LoadArgument(signature, first.Name)
					body.LoadArgument(signature, second.Name)
					body.Op(operation)
				})
			},
		}
	}
	kernels := []kernel{
		division("divideSigned", "q", func(body *asmgen_arch_wasm.Body) { body.DivideSigned64("R0", "R1", "zero") }),
		division("remainderSigned", "r", func(body *asmgen_arch_wasm.Body) { body.RemainderSigned64("R0", "R1", "zero") }),
		division("divideUnsigned", "q", func(body *asmgen_arch_wasm.Body) { body.DivideUnsigned64("R0", "R1", "zero") }),
		division("remainderUnsigned", "r", func(body *asmgen_arch_wasm.Body) { body.RemainderUnsigned64("R0", "R1", "zero") }),
		unary("widenInt8", asmgen.Parameter{Name: "v", Kind: asmgen.ParameterInt8}, word("ret"), asmwasm.I64ExtendI32S),
		unary("widenInt16", asmgen.Parameter{Name: "v", Kind: asmgen.ParameterInt16}, word("ret"), asmwasm.I64ExtendI32S),
		unary("widenWord16", asmgen.Parameter{Name: "v", Kind: asmgen.ParameterWord16}, word("ret"), asmwasm.I64ExtendI32U),
		unary("signExtend8", word("v"), word("ret"), asmwasm.I64Extend8S),
		binary("rotateLeft", word("v"), word("n"), asmwasm.I64Rotl),
		binary("copySign", float("x"), float("y"), asmwasm.F64Copysign),
		unary("floatBits", float("x"), word("ret"), asmwasm.I64ReinterpretF64),
		unary("nearest", float("x"), float("ret"), asmwasm.F64Nearest),
		{
			name:      "dot",
			arguments: []asmgen.Parameter{{Name: "a", Kind: asmgen.ParameterSlice}, {Name: "b", Kind: asmgen.ParameterSlice}},
			results:   []asmgen.Parameter{float("ret")},
			emit:      emitDot,
		},
	}
	handlers := make([]asmgen.HandlerDefinition[asmgen.ArchitecturePort], 0, len(kernels))
	for _, current := range kernels {
		handlers = append(handlers, asmgen.HandlerDefinition[asmgen.ArchitecturePort]{
			Name:  current.name,
			Flags: "NOSPLIT",
			Emit: func(e *asmgen.Emitter, _ asmgen.ArchitecturePort) {
				signature, err := asmgen.NewSignature(current.arguments, current.results)
				if err != nil {
					e.Fail("%s signature: %w", current.name, err)
					return
				}
				body := asmgen_arch_wasm.NewBody(e)
				current.emit(body, signature)
				body.Return()
			},
			FrameSize: frameSize(current.arguments, current.results),
		})
	}
	return handlers
}

func emitDot(body *asmgen_arch_wasm.Body, signature asmgen.Signature) {
	loadLocal(body, signature, "a_base", "R1")
	loadLocal(body, signature, "b_base", "R2")
	loadLocal(body, signature, "a_len", "R0")
	body.Op(asmwasm.F64Const, "$(0.0)")
	body.Op(asmwasm.Set, "F16")
	multiplyAdd := func(offset int) {
		body.Op(asmwasm.Get, "F16")
		body.LoadAt(asmwasm.F64Load, "R1", offset)
		body.LoadAt(asmwasm.F64Load, "R2", offset)
		body.Op(asmwasm.F64Mul)
		body.Op(asmwasm.F64Add)
		body.Op(asmwasm.Set, "F16")
	}
	body.CountedLoop("pairs", "R0", 2, 16, []string{"R1", "R2"}, func() {
		multiplyAdd(0)
		multiplyAdd(8)
	})
	body.Op(asmwasm.Get, "R0")
	body.Op(asmwasm.I64Eqz)
	body.Op(asmwasm.I32Eqz)
	body.If("", func() { multiplyAdd(0) })
	body.StoreResult(signature, "ret", func() { body.Op(asmwasm.Get, "F16") })
}

func loadLocal(body *asmgen_arch_wasm.Body, signature asmgen.Signature, slot string, local string) {
	body.LoadArgument(signature, slot)
	body.Op(asmwasm.Set, local)
}

func frameSize(arguments []asmgen.Parameter, results []asmgen.Parameter) string {
	signature, err := asmgen.NewSignature(arguments, results)
	if err != nil {
		return "invalid"
	}
	frame, err := signature.FrameSize(0)
	if err != nil {
		return "invalid"
	}
	return frame
}
