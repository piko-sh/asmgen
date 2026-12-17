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

func TestMemoryHelpersEmitAddressArithmetic(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		emit     func(body *Body)
		name     string
		expected string
	}{
		{name: "immediate", emit: func(body *Body) { body.Op(asmwasm.I64Const, Immediate(-16)) }, expected: "\tI64Const $-16\n"},
		{name: "load pointer", emit: func(body *Body) { body.LoadPointer("R1") }, expected: "\tGet R1\n\tI32WrapI64\n"},
		{name: "load at an offset", emit: func(body *Body) { body.LoadAt(asmwasm.V128Load, "R2", 32) }, expected: "\tGet R2\n\tI32WrapI64\n\tV128Load $32\n"},
		{name: "store scalar at an offset", emit: func(body *Body) {
			body.StoreAt(asmwasm.F64Store, "R2", 16, func() { body.Op(asmwasm.Get, "F0") })
		}, expected: "\tGet R2\n\tI32WrapI64\n\tGet F0\n\tF64Store $16\n"},
		{name: "store v128 at an offset", emit: func(body *Body) {
			body.StoreAt(asmwasm.V128Store, "R2", 32, func() { body.Op(asmwasm.Get, "V0") })
		}, expected: "\tGet R2\n\tI32WrapI64\n\tGet V0\n\tV128Store $0, $32\n"},
		{name: "step forwards", emit: func(body *Body) { body.Step("R3", 16) }, expected: "\tGet R3\n\tI64Const $16\n\tI64Add\n\tSet R3\n"},
		{name: "step backwards", emit: func(body *Body) { body.Step("R3", -2) }, expected: "\tGet R3\n\tI64Const $2\n\tI64Sub\n\tSet R3\n"},
		{name: "zero step emits nothing", emit: func(body *Body) { body.Step("R3", 0) }, expected: ""},
		{
			name: "counted loop tests at the bottom",
			emit: func(body *Body) {
				body.CountedLoop("dot", "R0", 2, 16, []string{"R1"}, func() { body.Op(asmwasm.Nop) })
			},
			expected: "\tBlock\n" +
				"\t\tGet R0\n\t\tI64Const $2\n\t\tI64LtU\n\t\tBrIf $0\n" +
				"\t\tLoop\n" +
				"\t\t\tNop\n" +
				"\t\t\tGet R1\n\t\t\tI64Const $16\n\t\t\tI64Add\n\t\t\tSet R1\n" +
				"\t\t\tGet R0\n\t\t\tI64Const $2\n\t\t\tI64Sub\n\t\t\tSet R0\n" +
				"\t\t\tGet R0\n\t\t\tI64Const $2\n\t\t\tI64GeU\n\t\t\tBrIf $0\n" +
				"\t\tEnd\n" +
				"\tEnd\n",
		},
		{
			name: "branching to the loop label leaves it",
			emit: func(body *Body) {
				body.CountedLoop("scan", "R0", 1, 0, nil, func() { body.Br("scan") })
			},
			expected: "\tBlock\n" +
				"\t\tGet R0\n\t\tI64Const $1\n\t\tI64LtU\n\t\tBrIf $0\n" +
				"\t\tLoop\n" +
				"\t\t\tBr $1\n" +
				"\t\t\tGet R0\n\t\t\tI64Const $1\n\t\t\tI64Sub\n\t\t\tSet R0\n" +
				"\t\t\tGet R0\n\t\t\tI64Const $1\n\t\t\tI64GeU\n\t\t\tBrIf $0\n" +
				"\t\tEnd\n" +
				"\tEnd\n",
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

func TestMemoryHelpersRejectInvalidArguments(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		emit    func(body *Body)
		name    string
		wantErr string
	}{
		{name: "negative load offset", emit: func(body *Body) { body.LoadAt(asmwasm.F64Load, "R1", -8) }, wantErr: "F64Load from R1 at offset -8"},
		{name: "overflow load offset", emit: func(body *Body) { body.LoadAt(asmwasm.F64Load, "R1", 1<<32) }, wantErr: "wasm memory offset must be in"},
		{name: "negative store offset", emit: func(body *Body) { body.StoreAt(asmwasm.F64Store, "R1", -8, func() {}) }, wantErr: "F64Store to R1 at offset -8"},
		{name: "nil store callback", emit: func(body *Body) { body.StoreAt(asmwasm.F64Store, "R1", 0, nil) }, wantErr: "requires a non-nil value callback"},
		{name: "loop with empty label", emit: func(body *Body) { body.CountedLoop("", "R0", 1, 8, nil, func() {}) }, wantErr: "counted loop requires non-empty operands; operand 1 of 2 is blank"},
		{name: "loop with blank counter", emit: func(body *Body) { body.CountedLoop("done", " ", 1, 8, nil, func() {}) }, wantErr: "counted loop requires non-empty operands; operand 2 of 2 is blank"},
		{name: "loop with nil step", emit: func(body *Body) { body.CountedLoop("l", "R0", 1, 8, nil, nil) }, wantErr: `counted loop "l" requires a non-nil step callback`},
		{name: "loop consuming nothing", emit: func(body *Body) { body.CountedLoop("l", "R0", 0, 8, nil, func() {}) }, wantErr: `counted loop "l": each 0 must be positive`},
		{name: "loop with a negative stride", emit: func(body *Body) { body.CountedLoop("l", "R0", 1, -8, nil, func() {}) }, wantErr: "stride -8 non-negative"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			emitter := asmgen.NewEmitter()
			testCase.emit(NewBody(emitter))
			assert.Empty(t, emitter.String())
			require.ErrorIs(t, emitter.Err(), asmgen.ErrHandlerEmission)
			assert.ErrorContains(t, emitter.Err(), testCase.wantErr)
		})
	}
}
