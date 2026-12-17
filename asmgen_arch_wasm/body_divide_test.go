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
)

func TestDivisionHelpersGuardTheDivisor(t *testing.T) {
	t.Parallel()

	const zeroGuard = "\t\tGet R1\n\t\tI64Eqz\n\t\tBrIf $0\n"
	testCases := []struct {
		emit     func(body *Body)
		name     string
		expected string
	}{
		{
			name: "signed division substitutes the minus one divisor",
			emit: func(body *Body) { body.DivideSigned64("R0", "R1", "zero") },
			expected: zeroGuard +
				"\t\tI64Const $0\n\t\tGet R0\n\t\tI64Sub\n" +
				"\t\tGet R0\n" +
				"\t\tI64Const $1\n\t\tGet R1\n\t\tGet R1\n\t\tI64Const $-1\n\t\tI64Eq\n\t\tSelect\n" +
				"\t\tI64DivS\n" +
				"\t\tGet R1\n\t\tI64Const $-1\n\t\tI64Eq\n\t\tSelect\n",
		},
		{name: "unsigned division", emit: func(body *Body) { body.DivideUnsigned64("R0", "R1", "zero") }, expected: zeroGuard + "\t\tGet R0\n\t\tGet R1\n\t\tI64DivU\n"},
		{name: "signed remainder", emit: func(body *Body) { body.RemainderSigned64("R0", "R1", "zero") }, expected: zeroGuard + "\t\tGet R0\n\t\tGet R1\n\t\tI64RemS\n"},
		{name: "unsigned remainder", emit: func(body *Body) { body.RemainderUnsigned64("R0", "R1", "zero") }, expected: zeroGuard + "\t\tGet R0\n\t\tGet R1\n\t\tI64RemU\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			emitter := asmgen.NewEmitter()
			body := NewBody(emitter)
			body.Block("zero", func() { testCase.emit(body) })
			require.NoError(t, emitter.Err())
			assert.Equal(t, "\tBlock\n"+testCase.expected+"\tEnd\n", emitter.String())
			require.NoError(t, validateBody(t.Context(), emitter.String()))
		})
	}
}

func TestDivisionHelpersNeedAnOpenZeroScope(t *testing.T) {
	t.Parallel()

	emitter := asmgen.NewEmitter()
	NewBody(emitter).DivideSigned64("R0", "R1", "zero")
	require.ErrorIs(t, emitter.Err(), asmgen.ErrHandlerEmission)
	assert.ErrorContains(t, emitter.Err(), `BrIf to "zero"`)
}
