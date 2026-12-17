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

package asmgen_arch_wasm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmwasm"
)

func TestBodyEmitsBalancedStructuredControl(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		emit     func(body *Body)
		name     string
		expected string
	}{
		{
			name: "branches resolve to relative depths",
			emit: func(body *Body) {
				body.Block("done", func() {
					body.Loop("next", func() {
						body.BrIf("done")
						body.Br("next")
					})
				})
			},
			expected: "\tBlock\n\t\tLoop\n\t\t\tBrIf $1\n\t\t\tBr $0\n\t\tEnd\n\tEnd\n",
		},
		{
			name: "if with else arm",
			emit: func(body *Body) {
				body.IfElse("choice", func() { body.Op(asmwasm.Nop) }, func() { body.Br("choice") })
			},
			expected: "\tIf\n\t\tNop\n\tElse\n\t\tBr $0\n\tEnd\n",
		},
		{
			name: "if without else",
			emit: func(body *Body) {
				body.If("", func() { body.Op(asmwasm.I64Const, "$1") })
			},
			expected: "\tIf\n\t\tI64Const $1\n\tEnd\n",
		},
		{
			name: "branch table lowers to compare chains",
			emit: func(body *Body) {
				body.Block("other", func() {
					body.Block("zero", func() { body.BrTable("R3", "other", "zero") })
				})
			},
			expected: "\tBlock\n\t\tBlock\n\t\t\tGet R3\n\t\t\tI64Const $0\n\t\t\tI64Eq\n\t\t\tBrIf $0\n\t\t\tBr $1\n\t\tEnd\n\tEnd\n",
		},
		{
			name:     "call and return at the top level",
			emit:     func(body *Body) { body.Call("runtime·memmove(SB)"); body.Return() },
			expected: "\tCALL runtime·memmove(SB)\n\tRET\n",
		},
		{
			name:     "operands are comma separated",
			emit:     func(body *Body) { body.Op(asmwasm.F64x2ExtractLane, "$0", "$1") },
			expected: "\tF64x2ExtractLane $0, $1\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			emitter := asmgen.NewEmitter()
			testCase.emit(NewBody(emitter))
			require.NoError(t, emitter.Err())
			assert.Equal(t, testCase.expected, emitter.String())
			require.NoError(t, validateBody(t.Context(), emitter.String()))
		})
	}
}

func TestBodyRecordsMistakesOnTheEmitter(t *testing.T) {
	t.Parallel()

	signature, err := asmgen.NewSignature([]asmgen.Parameter{{Name: "a", Kind: asmgen.ParameterSlice}}, nil)
	require.NoError(t, err)
	testCases := []struct {
		emit    func(body *Body)
		name    string
		wantErr string
	}{
		{
			name:    "branch to a label that is not open",
			emit:    func(body *Body) { body.Block("done", func() { body.Br("missing") }) },
			wantErr: `Br to "missing": no enclosing Block, Loop or If has that label (open: Block done)`,
		},
		{
			name:    "branch at the top level",
			emit:    func(body *Body) { body.BrIf("done") },
			wantErr: "open: the top level",
		},
		{
			name:    "an unlabelled if is not a branch target",
			emit:    func(body *Body) { body.If("", func() { body.Br("") }) },
			wantErr: `Br to ""`,
		},
		{
			name:    "call inside a loop",
			emit:    func(body *Body) { body.Loop("next", func() { body.Call("f(SB)") }) },
			wantErr: "CALL f(SB) inside Loop next",
		},
		{
			name:    "unknown argument slot",
			emit:    func(body *Body) { body.LoadArgument(signature, "b_base") },
			wantErr: `loading argument: asmgen: unknown signature slot: "b_base"`,
		},
		{
			name:    "unknown result slot",
			emit:    func(body *Body) { body.StoreResult(signature, "ret", func() {}) },
			wantErr: `storing result: asmgen: unknown signature slot: "ret"`,
		},
		{
			name:    "nil block callback",
			emit:    func(body *Body) { body.Block("done", nil) },
			wantErr: `Block "done" requires a non-nil contents callback`,
		},
		{
			name:    "nil loop callback",
			emit:    func(body *Body) { body.Loop("next", nil) },
			wantErr: `Loop "next" requires a non-nil contents callback`,
		},
		{
			name:    "nil if callback",
			emit:    func(body *Body) { body.If("cond", nil) },
			wantErr: `If "cond" requires a non-nil contents callback`,
		},
		{
			name:    "nil if-else callback",
			emit:    func(body *Body) { body.IfElse("cond", func() {}, nil) },
			wantErr: `IfElse "cond" requires non-nil then and otherwise callbacks`,
		},
		{
			name:    "nil store result callback",
			emit:    func(body *Body) { body.StoreResult(signature, "a_base", nil) },
			wantErr: `storing result "a_base" requires a non-nil value callback`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			emitter := asmgen.NewEmitter()
			testCase.emit(NewBody(emitter))
			require.ErrorContains(t, emitter.Err(), testCase.wantErr)
		})
	}
}

func TestFrameAccessorsPickTheMnemonicForTheSlotKind(t *testing.T) {
	t.Parallel()

	signature, err := asmgen.NewSignature(
		[]asmgen.Parameter{
			{Name: "word", Kind: asmgen.ParameterWord}, {Name: "narrow", Kind: asmgen.ParameterWord32},
			{Name: "flag", Kind: asmgen.ParameterByte}, {Name: "single", Kind: asmgen.ParameterFloat32},
			{Name: "double", Kind: asmgen.ParameterFloat64}, {Name: "signed", Kind: asmgen.ParameterInt8},
			{Name: "half", Kind: asmgen.ParameterWord16}, {Name: "signedHalf", Kind: asmgen.ParameterInt16},
			{Name: "signedWord", Kind: asmgen.ParameterInt32},
		},
		[]asmgen.Parameter{
			{Name: "r1", Kind: asmgen.ParameterWord}, {Name: "r2", Kind: asmgen.ParameterWord32},
			{Name: "r3", Kind: asmgen.ParameterByte}, {Name: "r4", Kind: asmgen.ParameterFloat32},
			{Name: "r5", Kind: asmgen.ParameterFloat64}, {Name: "r6", Kind: asmgen.ParameterInt8},
			{Name: "r7", Kind: asmgen.ParameterWord16}, {Name: "r8", Kind: asmgen.ParameterInt16},
			{Name: "r9", Kind: asmgen.ParameterInt32},
		},
	)
	require.NoError(t, err)
	testCases := []struct {
		name     string
		argument string
		load     string
		result   string
		store    string
	}{
		{name: "word", argument: "word", load: "\tI64Load word+0(FP)\n", result: "r1", store: "\tI64Store r1+48(FP)\n"},
		{name: "word32", argument: "narrow", load: "\tI32Load narrow+8(FP)\n", result: "r2", store: "\tI32Store r2+56(FP)\n"},
		{name: "byte", argument: "flag", load: "\tI32Load8U flag+12(FP)\n", result: "r3", store: "\tI32Store8 r3+60(FP)\n"},
		{name: "float32", argument: "single", load: "\tF32Load single+16(FP)\n", result: "r4", store: "\tF32Store r4+64(FP)\n"},
		{name: "float64", argument: "double", load: "\tF64Load double+24(FP)\n", result: "r5", store: "\tF64Store r5+72(FP)\n"},
		{name: "int8", argument: "signed", load: "\tI32Load8S signed+32(FP)\n", result: "r6", store: "\tI32Store8 r6+80(FP)\n"},
		{name: "word16", argument: "half", load: "\tI32Load16U half+34(FP)\n", result: "r7", store: "\tI32Store16 r7+82(FP)\n"},
		{name: "int16", argument: "signedHalf", load: "\tI32Load16S signedHalf+36(FP)\n", result: "r8", store: "\tI32Store16 r8+84(FP)\n"},
		{name: "int32", argument: "signedWord", load: "\tI32Load signedWord+40(FP)\n", result: "r9", store: "\tI32Store r9+88(FP)\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			loads := asmgen.NewEmitter()
			NewBody(loads).LoadArgument(signature, testCase.argument)
			assert.Equal(t, testCase.load, loads.String())

			stores := asmgen.NewEmitter()
			body := NewBody(stores)
			body.StoreResult(signature, testCase.result, func() { body.Op(asmwasm.Get, "R0") })
			assert.Equal(t, "\tGet SP\n\tGet R0\n"+testCase.store, stores.String())
		})
	}
}
