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

package asmgen_arch_s390x

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
)

func TestRawVectorEncodersMatchLLVM(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		encode   func() ([encodedInstructionLength]byte, error)
		name     string
		expected [encodedInstructionLength]byte
	}{
		{
			name: "vfasb v18, v16, v17 sets three RXB bits",
			encode: func() ([encodedInstructionLength]byte, error) {
				return encodeVRRc(0xe7e3, "V18", "V16", "V17", 2, 0, 0)
			},
			expected: [encodedInstructionLength]byte{0xe7, 0x20, 0x10, 0x00, 0x2e, 0xe3},
		},
		{
			name:     "vfasb v1, v17, v2 sets only the second RXB bit",
			encode:   func() ([encodedInstructionLength]byte, error) { return encodeVRRc(0xe7e3, "V1", "V17", "V2", 2, 0, 0) },
			expected: [encodedInstructionLength]byte{0xe7, 0x11, 0x20, 0x00, 0x24, 0xe3},
		},
		{
			name:     "vfssb v20, v3, v28 sets the first and third RXB bits",
			encode:   func() ([encodedInstructionLength]byte, error) { return encodeVRRc(0xe7e2, "V20", "V3", "V28", 2, 0, 0) },
			expected: [encodedInstructionLength]byte{0xe7, 0x43, 0xc0, 0x00, 0x2a, 0xe2},
		},
		{
			name:     "vfsqsb v17, v16 sets two RXB bits",
			encode:   func() ([encodedInstructionLength]byte, error) { return encodeVRRa(0xe7ce, "V17", "V16", 2, 0, 0) },
			expected: [encodedInstructionLength]byte{0xe7, 0x10, 0x00, 0x00, 0x2c, 0xce},
		},
		{
			name:     "vfsqsb v21, v6 sets only the first RXB bit",
			encode:   func() ([encodedInstructionLength]byte, error) { return encodeVRRa(0xe7ce, "V21", "V6", 2, 0, 0) },
			expected: [encodedInstructionLength]byte{0xe7, 0x56, 0x00, 0x00, 0x28, 0xce},
		},
		{
			name: "vfmasb v19, v16, v17, v18 sets all RXB bits",
			encode: func() ([encodedInstructionLength]byte, error) {
				return encodeVRRe(0xe78f, "V19", "V16", "V17", "V18", 0, 2)
			},
			expected: [encodedInstructionLength]byte{0xe7, 0x30, 0x12, 0x00, 0x2f, 0x8f},
		},
		{
			name: "vfmasb v1, v17, v2, v30 sets the second and fourth RXB bits",
			encode: func() ([encodedInstructionLength]byte, error) {
				return encodeVRRe(0xe78f, "V1", "V17", "V2", "V30", 0, 2)
			},
			expected: [encodedInstructionLength]byte{0xe7, 0x11, 0x22, 0x00, 0xe5, 0x8f},
		},
		{
			name: "vfmssb v18, v3, v19, v4 sets the first and third RXB bits",
			encode: func() ([encodedInstructionLength]byte, error) {
				return encodeVRRe(0xe78e, "V18", "V3", "V19", "V4", 0, 2)
			},
			expected: [encodedInstructionLength]byte{0xe7, 0x23, 0x32, 0x00, 0x4a, 0x8e},
		},
		{
			name:     "vlbrf v16, 16(r3, r2)",
			encode:   func() ([encodedInstructionLength]byte, error) { return encodeVRX(0xe606, "V16", "R3", "R2", 16, 2) },
			expected: [encodedInstructionLength]byte{0xe6, 0x03, 0x20, 0x10, 0x28, 0x06},
		},
		{
			name:     "vlbrf v17, 4095(r3, r2) uses the full displacement",
			encode:   func() ([encodedInstructionLength]byte, error) { return encodeVRX(0xe606, "V17", "R3", "R2", 4095, 2) },
			expected: [encodedInstructionLength]byte{0xe6, 0x13, 0x2f, 0xff, 0x28, 0x06},
		},
		{
			name:     "vstbrq v30, 100(r5, r6)",
			encode:   func() ([encodedInstructionLength]byte, error) { return encodeVRX(0xe60e, "V30", "R5", "R6", 100, 4) },
			expected: [encodedInstructionLength]byte{0xe6, 0xe5, 0x60, 0x64, 0x48, 0x0e},
		},
		{
			name:     "vstbrh v16, 0(r2) with no index",
			encode:   func() ([encodedInstructionLength]byte, error) { return encodeVRX(0xe60e, "V16", "", "R2", 0, 1) },
			expected: [encodedInstructionLength]byte{0xe6, 0x00, 0x20, 0x00, 0x18, 0x0e},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			encoded, err := testCase.encode()
			require.NoError(t, err)
			assert.Equal(t, testCase.expected, encoded)
		})
	}
}

func TestRawVectorEncodersAcceptRegisterAliases(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		base     string
		expected byte
	}{
		{name: "LR is R14", base: "LR", expected: 0xe0},
		{name: "g is R13", base: "g", expected: 0xd0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			encoded, err := encodeVRX(0xe606, "V16", "", testCase.base, 0, 2)
			require.NoError(t, err)
			assert.Equal(t, testCase.expected, encoded[2])
		})
	}
}

func TestRawVectorEncodersRejectInvalidOperands(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		encode func() ([encodedInstructionLength]byte, error)
		name   string
	}{
		{name: "VRR-c general register destination", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRc(0xe7e3, "R1", "V16", "V17", 2, 0, 0)
		}},
		{name: "VRR-c register beyond V31", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRc(0xe7e3, "V18", "V32", "V17", 2, 0, 0)
		}},
		{name: "VRR-c negative register", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRc(0xe7e3, "V18", "V16", "V-1", 2, 0, 0)
		}},
		{name: "VRR-c mask beyond four bits", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRc(0xe7e3, "V18", "V16", "V17", 16, 0, 0)
		}},
		{name: "VRR-a bad destination", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRa(0xe7ce, "bad", "V16", 2, 0, 0)
		}},
		{name: "VRR-a bad source", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRa(0xe7ce, "V17", "bad", 2, 0, 0)
		}},
		{name: "VRR-a mask beyond four bits", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRa(0xe7ce, "V17", "V16", 16, 0, 0)
		}},
		{name: "VRR-e bad third source", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRe(0xe78f, "V19", "V16", "V17", "bad", 0, 2)
		}},
		{name: "VRR-e mask beyond four bits", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRRe(0xe78f, "V19", "V16", "V17", "V18", 16, 2)
		}},
		{name: "VRX displacement beyond 4095", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V16", "", "R2", 4096, 2)
		}},
		{name: "VRX negative displacement", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V16", "", "R2", -1, 2)
		}},
		{name: "VRX mask beyond four bits", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V16", "", "R2", 0, 16)
		}},
		{name: "VRX R0 index", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V16", "R0", "R2", 0, 2)
		}},
		{name: "VRX R0 base", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V16", "", "R0", 0, 2)
		}},
		{name: "VRX signed vector register", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V+16", "", "R2", 0, 2)
		}},
		{name: "VRX bad index", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V16", "bad", "R2", 0, 2)
		}},
		{name: "VRX general register beyond R15", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V16", "", "R16", 0, 2)
		}},
		{name: "VRX SP is not a register", encode: func() ([encodedInstructionLength]byte, error) {
			return encodeVRX(0xe606, "V16", "", "SP", 0, 2)
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := testCase.encode()
			require.ErrorIs(t, err, ErrInvalidOperand)
		})
	}
}

func TestFeatureGatedEncodersRequireTheirFeatureLevel(t *testing.T) {
	t.Parallel()

	z13 := New()
	testCases := []struct {
		emit func(e *asmgen.Emitter)
		name string
	}{
		{name: "VFASB on z13", emit: func(e *asmgen.Emitter) { z13.EmitVFASB(e, "V16", "V17", "V18") }},
		{name: "VFSQSB on z13", emit: func(e *asmgen.Emitter) { z13.EmitVFSQSB(e, "V16", "V17") }},
		{name: "VFMASB on z13", emit: func(e *asmgen.Emitter) { z13.EmitVFMASB(e, "V16", "V17", "V18", "V19") }},
		{name: "VLBRF on z13", emit: func(e *asmgen.Emitter) { z13.EmitVLBRF(e, 0, "R2", "", "V16") }},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e := asmgen.NewEmitter()
			testCase.emit(e)
			require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
			assert.Empty(t, e.String())
		})
	}
}

func TestFeatureGatedEncodersEmitGoOperandOrder(t *testing.T) {
	t.Parallel()

	z15 := New(WithFeatureLevel(FeatureZ15VXE2))
	testCases := []struct {
		emit     func(e *asmgen.Emitter)
		name     string
		expected string
	}{
		{
			name:     "VFASB",
			emit:     func(e *asmgen.Emitter) { z15.EmitVFASB(e, "V16", "V17", "V18") },
			expected: "\tWORD    $0xe7210000 // VFASB V16, V17, V18\n\tBYTE    $0x2e\n\tBYTE    $0xe3\n",
		},
		{
			name:     "VFSSB subtracts the first operand from the second",
			emit:     func(e *asmgen.Emitter) { z15.EmitVFSSB(e, "V16", "V17", "V19") },
			expected: "\tWORD    $0xe7310000 // VFSSB V16, V17, V19\n\tBYTE    $0x2e\n\tBYTE    $0xe2\n",
		},
		{
			name:     "VFMSB",
			emit:     func(e *asmgen.Emitter) { z15.EmitVFMSB(e, "V16", "V17", "V18") },
			expected: "\tWORD    $0xe7210000 // VFMSB V16, V17, V18\n\tBYTE    $0x2e\n\tBYTE    $0xe7\n",
		},
		{
			name:     "VFDSB divides the second operand by the first",
			emit:     func(e *asmgen.Emitter) { z15.EmitVFDSB(e, "V16", "V17", "V19") },
			expected: "\tWORD    $0xe7310000 // VFDSB V16, V17, V19\n\tBYTE    $0x2e\n\tBYTE    $0xe5\n",
		},
		{
			name:     "VFSQSB",
			emit:     func(e *asmgen.Emitter) { z15.EmitVFSQSB(e, "V16", "V17") },
			expected: "\tWORD    $0xe7100000 // VFSQSB V16, V17\n\tBYTE    $0x2c\n\tBYTE    $0xce\n",
		},
		{
			name:     "VFMASB",
			emit:     func(e *asmgen.Emitter) { z15.EmitVFMASB(e, "V16", "V17", "V18", "V19") },
			expected: "\tWORD    $0xe7301200 // VFMASB V16, V17, V18, V19\n\tBYTE    $0x2f\n\tBYTE    $0x8f\n",
		},
		{
			name:     "VFMSSB",
			emit:     func(e *asmgen.Emitter) { z15.EmitVFMSSB(e, "V16", "V17", "V18", "V19") },
			expected: "\tWORD    $0xe7301200 // VFMSSB V16, V17, V18, V19\n\tBYTE    $0x2f\n\tBYTE    $0x8e\n",
		},
		{
			name:     "VLBRH",
			emit:     func(e *asmgen.Emitter) { z15.EmitVLBRH(e, 0, "R2", "", "V16") },
			expected: "\tWORD    $0xe6002000 // VLBRH (R2), V16\n\tBYTE    $0x18\n\tBYTE    $0x06\n",
		},
		{
			name:     "VLBRF with index",
			emit:     func(e *asmgen.Emitter) { z15.EmitVLBRF(e, 16, "R2", "R3", "V16") },
			expected: "\tWORD    $0xe6032010 // VLBRF 16(R2)(R3*1), V16\n\tBYTE    $0x28\n\tBYTE    $0x06\n",
		},
		{
			name:     "VLBRG",
			emit:     func(e *asmgen.Emitter) { z15.EmitVLBRG(e, 0, "R2", "", "V16") },
			expected: "\tWORD    $0xe6002000 // VLBRG (R2), V16\n\tBYTE    $0x38\n\tBYTE    $0x06\n",
		},
		{
			name:     "VLBRQ",
			emit:     func(e *asmgen.Emitter) { z15.EmitVLBRQ(e, 0, "R2", "", "V16") },
			expected: "\tWORD    $0xe6002000 // VLBRQ (R2), V16\n\tBYTE    $0x48\n\tBYTE    $0x06\n",
		},
		{
			name:     "VSTBRH writes the vector register first",
			emit:     func(e *asmgen.Emitter) { z15.EmitVSTBRH(e, "V16", 0, "R2", "") },
			expected: "\tWORD    $0xe6002000 // VSTBRH V16, (R2)\n\tBYTE    $0x18\n\tBYTE    $0x0e\n",
		},
		{
			name:     "VSTBRF",
			emit:     func(e *asmgen.Emitter) { z15.EmitVSTBRF(e, "V16", 0, "R2", "") },
			expected: "\tWORD    $0xe6002000 // VSTBRF V16, (R2)\n\tBYTE    $0x28\n\tBYTE    $0x0e\n",
		},
		{
			name:     "VSTBRG",
			emit:     func(e *asmgen.Emitter) { z15.EmitVSTBRG(e, "V16", 0, "R2", "") },
			expected: "\tWORD    $0xe6002000 // VSTBRG V16, (R2)\n\tBYTE    $0x38\n\tBYTE    $0x0e\n",
		},
		{
			name:     "VSTBRQ",
			emit:     func(e *asmgen.Emitter) { z15.EmitVSTBRQ(e, "V30", 100, "R6", "R5") },
			expected: "\tWORD    $0xe6e56064 // VSTBRQ V30, 100(R6)(R5*1)\n\tBYTE    $0x48\n\tBYTE    $0x0e\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e := asmgen.NewEmitter()
			testCase.emit(e)
			require.NoError(t, e.Err())
			assert.Equal(t, testCase.expected, e.String())
			require.NoError(t, z15.ValidateHandler(t.Context(), "encoded", e.String()))
		})
	}
}

func TestFeatureGatedEncodersRejectInvalidOperands(t *testing.T) {
	t.Parallel()

	z15 := New(WithFeatureLevel(FeatureZ15VXE2))
	testCases := []struct {
		emit func(e *asmgen.Emitter)
		name string
	}{
		{name: "R0 base after trimming", emit: func(e *asmgen.Emitter) { z15.EmitVLBRF(e, 0, " R0 ", "", "V16") }},
		{name: "R0 index", emit: func(e *asmgen.Emitter) { z15.EmitVLBRF(e, 0, "R2", "R0", "V16") }},
		{name: "reserved R10 base", emit: func(e *asmgen.Emitter) { z15.EmitVLBRF(e, 0, "R10", "", "V16") }},
		{name: "reserved R11 index", emit: func(e *asmgen.Emitter) { z15.EmitVLBRF(e, 0, "R2", "R11", "V16") }},
		{name: "general register as vector source", emit: func(e *asmgen.Emitter) { z15.EmitVFASB(e, "R2", "V17", "V18") }},
		{name: "displacement beyond 4095", emit: func(e *asmgen.Emitter) { z15.EmitVSTBRG(e, "V16", 4096, "R2", "") }},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			e := asmgen.NewEmitter()
			testCase.emit(e)
			require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
			assert.Empty(t, e.String())
		})
	}
}
