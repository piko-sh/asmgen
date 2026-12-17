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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_ppc64"
)

func TestEncodeXX3AndXX2(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		encode   func() (uint32, error)
		name     string
		expected uint32
	}{
		{
			name:     "xvadddp with VMX spellings",
			encode:   func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX3(96, "V0", "V1", "V2") },
			expected: 0xf0400b07,
		},
		{
			name:     "xvadddp with VSX spellings",
			encode:   func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX3(96, "VS32", "VS33", "VS34") },
			expected: 0xf0400b07,
		},
		{
			name:     "xvadddp with floating-point spellings",
			encode:   func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX3(96, "F0", "F1", "F2") },
			expected: 0xf0400b00,
		},
		{
			name:     "xvsqrtdp",
			encode:   func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX2(203, "V1", "V2") },
			expected: 0xf0400b2f,
		},
		{
			name:     "largest XX2 extended opcode",
			encode:   func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX2(511, "VS0", "VS0") },
			expected: 0xf00007fc,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			word, err := testCase.encode()
			require.NoError(t, err)
			assert.Equal(t, testCase.expected, word)
		})
	}
}

func TestEncodeRejectsInvalidOperands(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		expected error
		encode   func() (uint32, error)
		name     string
	}{
		{name: "XX3 extended opcode beyond 8 bits", expected: asmgen_arch_ppc64.ErrInvalidExtendedOpcode,
			encode: func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX3(256, "V0", "V1", "V2") }},
		{name: "XX2 extended opcode beyond 9 bits", expected: asmgen_arch_ppc64.ErrInvalidExtendedOpcode,
			encode: func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX2(512, "V1", "V2") }},
	}
	for _, invalid := range []string{"R3", "VS64", "V32", "F32", "VS-1", "VS+1", "V+0", "F+1", "CR0", ""} {
		testCases = append(testCases,
			struct {
				expected error
				encode   func() (uint32, error)
				name     string
			}{name: "XX3 first source " + invalid, expected: asmgen_arch_ppc64.ErrInvalidRegister,
				encode: func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX3(96, invalid, "V1", "V2") }},
			struct {
				expected error
				encode   func() (uint32, error)
				name     string
			}{name: "XX3 second source " + invalid, expected: asmgen_arch_ppc64.ErrInvalidRegister,
				encode: func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX3(96, "V0", invalid, "V2") }},
			struct {
				expected error
				encode   func() (uint32, error)
				name     string
			}{name: "XX3 target " + invalid, expected: asmgen_arch_ppc64.ErrInvalidRegister,
				encode: func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX3(96, "V0", "V1", invalid) }},
			struct {
				expected error
				encode   func() (uint32, error)
				name     string
			}{name: "XX2 source " + invalid, expected: asmgen_arch_ppc64.ErrInvalidRegister,
				encode: func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX2(203, invalid, "V2") }},
			struct {
				expected error
				encode   func() (uint32, error)
				name     string
			}{name: "XX2 target " + invalid, expected: asmgen_arch_ppc64.ErrInvalidRegister,
				encode: func() (uint32, error) { return asmgen_arch_ppc64.EncodeXX2(203, "V1", invalid) }},
		)
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := testCase.encode()
			require.ErrorIs(t, err, testCase.expected)
		})
	}
}

func TestEmitAllVSXFloatInstructions(t *testing.T) {
	t.Parallel()

	architecture := asmgen_arch_ppc64.NewLittleEndian()
	emitter := asmgen.NewEmitter()
	architecture.EmitXVADDDP(emitter, "V0", "V1", "V2")
	architecture.EmitXVSUBDP(emitter, "V0", "V1", "V2")
	architecture.EmitXVMULDP(emitter, "V0", "V1", "V2")
	architecture.EmitXVDIVDP(emitter, "V0", "V1", "V2")
	architecture.EmitXVMADDADP(emitter, "V0", "V1", "V2")
	architecture.EmitXVMAXDP(emitter, "V0", "V1", "V2")
	architecture.EmitXVMINDP(emitter, "V0", "V1", "V2")
	architecture.EmitXVSQRTDP(emitter, "V1", "V2")
	architecture.EmitXVADDSP(emitter, "V0", "V1", "V2")
	architecture.EmitXVSUBSP(emitter, "V0", "V1", "V2")
	architecture.EmitXVMULSP(emitter, "V0", "V1", "V2")
	architecture.EmitXVDIVSP(emitter, "V0", "V1", "V2")
	architecture.EmitXVMADDASP(emitter, "V0", "V1", "V2")
	architecture.EmitXVMAXSP(emitter, "V0", "V1", "V2")
	architecture.EmitXVMINSP(emitter, "V0", "V1", "V2")
	architecture.EmitXVSQRTSP(emitter, "V1", "V2")
	require.NoError(t, emitter.Err())
	assert.Contains(t, emitter.String(), "\tWORD    $0xf0400b07 // XVADDDP V0, V1, V2\n")
	assert.Contains(t, emitter.String(), "\tWORD    $0xf0400b2f // XVSQRTDP V1, V2\n")
}

func TestEmitVSXFloatInstructionsRejectInvalidRegisters(t *testing.T) {
	t.Parallel()

	architecture := asmgen_arch_ppc64.NewLittleEndian()
	testCases := []struct {
		call func(e *asmgen.Emitter)
		name string
	}{
		{name: "XX3 general register", call: func(e *asmgen.Emitter) { architecture.EmitXVADDDP(e, "R3", "V1", "V2") }},
		{name: "XX2 general register", call: func(e *asmgen.Emitter) { architecture.EmitXVSQRTDP(e, "R3", "V2") }},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			emitter := asmgen.NewEmitter()
			testCase.call(emitter)
			require.ErrorIs(t, emitter.Err(), asmgen.ErrHandlerEmission)
			require.ErrorIs(t, emitter.Err(), asmgen_arch_ppc64.ErrInvalidRegister)
			assert.Empty(t, emitter.String())
		})
	}
}
