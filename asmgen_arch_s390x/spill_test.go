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
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_s390x"
)

func TestVectorSpillHelpersEmitLaneMoves(t *testing.T) {
	t.Parallel()

	arch := asmgen_arch_s390x.New()
	e := asmgen.NewEmitter()
	arch.SpillToVectorRegister(e, "R2", "V16", 0)
	arch.SpillToVectorRegister(e, "R3", "V16", 1)
	arch.RestoreFromVectorRegister(e, "V16", 0, "R4")
	arch.RestoreFromVectorRegister(e, "V16", 1, "R5")
	require.NoError(t, e.Err())
	assert.Equal(t,
		"\tVLVGG   $0, R2, V16\n"+
			"\tVLVGG   $1, R3, V16\n"+
			"\tVLGVG   $0, V16, R4\n"+
			"\tVLGVG   $1, V16, R5\n",
		e.String(),
	)
}

func TestVectorSpillHelpersRejectInvalidOperands(t *testing.T) {
	t.Parallel()

	arch := asmgen_arch_s390x.New()
	testCases := []struct {
		emit func(e *asmgen.Emitter)
		name string
	}{
		{name: "spill to aliasing V15", emit: func(e *asmgen.Emitter) { arch.SpillToVectorRegister(e, "R2", "V15", 0) }},
		{name: "spill to signed register", emit: func(e *asmgen.Emitter) { arch.SpillToVectorRegister(e, "R2", "V+16", 0) }},
		{name: "spill beyond V31", emit: func(e *asmgen.Emitter) { arch.SpillToVectorRegister(e, "R2", "V32", 0) }},
		{name: "spill lane 2", emit: func(e *asmgen.Emitter) { arch.SpillToVectorRegister(e, "R2", "V16", 2) }},
		{name: "spill blank general register", emit: func(e *asmgen.Emitter) { arch.SpillToVectorRegister(e, " ", "V16", 0) }},
		{name: "restore from aliasing V0", emit: func(e *asmgen.Emitter) { arch.RestoreFromVectorRegister(e, "V0", 0, "R2") }},
		{name: "restore from signed register", emit: func(e *asmgen.Emitter) { arch.RestoreFromVectorRegister(e, "V+16", 0, "R2") }},
		{name: "restore lane -1", emit: func(e *asmgen.Emitter) { arch.RestoreFromVectorRegister(e, "V16", -1, "R2") }},
		{name: "restore blank general register", emit: func(e *asmgen.Emitter) { arch.RestoreFromVectorRegister(e, "V16", 0, "") }},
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

func TestNewSpillFrameRejectsInvalidBaseOffsets(t *testing.T) {
	t.Parallel()

	for _, baseOffset := range []int{-8, 0, 4, 12} {
		_, err := asmgen_arch_s390x.NewSpillFrame(baseOffset)
		require.ErrorIs(t, err, asmgen.ErrInvalidFrame, "base offset %d", baseOffset)
	}
}

func TestSpillFrameAllocatesConsecutiveSlots(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name               string
		expectedOffsets    []int
		baseOffset         int
		expectedSize       int
		expectedLocalsSize int
	}{
		{name: "empty frame", baseOffset: 8, expectedOffsets: nil, expectedSize: 0, expectedLocalsSize: 0},
		{name: "two slots above LR", baseOffset: 8, expectedOffsets: []int{8, 16}, expectedSize: 16, expectedLocalsSize: 16},
		{name: "one slot above outgoing arguments", baseOffset: 32, expectedOffsets: []int{32}, expectedSize: 8, expectedLocalsSize: 32},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			frame, err := asmgen_arch_s390x.NewSpillFrame(testCase.baseOffset)
			require.NoError(t, err)
			for index, expectedOffset := range testCase.expectedOffsets {
				offset, allocateErr := frame.Allocate("slot" + strconv.Itoa(index))
				require.NoError(t, allocateErr)
				assert.Equal(t, expectedOffset, offset)
			}
			assert.Equal(t, testCase.expectedSize, frame.Size())
			assert.Equal(t, testCase.expectedLocalsSize, frame.LocalsSize())
		})
	}
}

func TestSpillFrameRejectsInvalidSlots(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		call func(frame *asmgen_arch_s390x.SpillFrame) error
		name string
	}{
		{name: "empty name", call: func(frame *asmgen_arch_s390x.SpillFrame) error {
			_, err := frame.Allocate("")
			return err
		}},
		{name: "duplicate name", call: func(frame *asmgen_arch_s390x.SpillFrame) error {
			_, err := frame.Allocate("existing")
			return err
		}},
		{name: "offset of unknown slot", call: func(frame *asmgen_arch_s390x.SpillFrame) error {
			_, err := frame.Offset("missing")
			return err
		}},
		{name: "operand of unknown slot", call: func(frame *asmgen_arch_s390x.SpillFrame) error {
			_, err := frame.Operand("missing")
			return err
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			frame, err := asmgen_arch_s390x.NewSpillFrame(8)
			require.NoError(t, err)
			_, err = frame.Allocate("existing")
			require.NoError(t, err)
			require.ErrorIs(t, testCase.call(frame), asmgen_arch_s390x.ErrInvalidSpillSlot)
		})
	}
}

func TestSpillFrameStoreAndLoadEmitR15Operands(t *testing.T) {
	t.Parallel()

	frame, err := asmgen_arch_s390x.NewSpillFrame(8)
	require.NoError(t, err)
	_, err = frame.Allocate("floatsBase")
	require.NoError(t, err)
	_, err = frame.Allocate("codeLength")
	require.NoError(t, err)

	e := asmgen.NewEmitter()
	frame.Store(e, "R2", "floatsBase")
	frame.Load(e, "codeLength", "R3")
	require.NoError(t, e.Err())
	assert.Equal(t, "\tMOVD    R2, 8(R15)\n\tMOVD    16(R15), R3\n", e.String())
}

func TestSpillFrameStoreAndLoadRejectInvalidSlots(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		emit          func(frame *asmgen_arch_s390x.SpillFrame, e *asmgen.Emitter)
		expectedError error
		name          string
	}{
		{
			name:          "store to unknown slot",
			emit:          func(frame *asmgen_arch_s390x.SpillFrame, e *asmgen.Emitter) { frame.Store(e, "R2", "missing") },
			expectedError: asmgen_arch_s390x.ErrInvalidSpillSlot,
		},
		{
			name:          "load from unknown slot",
			emit:          func(frame *asmgen_arch_s390x.SpillFrame, e *asmgen.Emitter) { frame.Load(e, "missing", "R2") },
			expectedError: asmgen_arch_s390x.ErrInvalidSpillSlot,
		},
		{
			name:          "store of blank register",
			emit:          func(frame *asmgen_arch_s390x.SpillFrame, e *asmgen.Emitter) { frame.Store(e, "", "slot") },
			expectedError: asmgen.ErrHandlerEmission,
		},
		{
			name:          "load into blank register",
			emit:          func(frame *asmgen_arch_s390x.SpillFrame, e *asmgen.Emitter) { frame.Load(e, "slot", " ") },
			expectedError: asmgen.ErrHandlerEmission,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			frame, err := asmgen_arch_s390x.NewSpillFrame(8)
			require.NoError(t, err)
			_, err = frame.Allocate("slot")
			require.NoError(t, err)
			e := asmgen.NewEmitter()
			testCase.emit(frame, e)
			require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
			require.ErrorIs(t, e.Err(), testCase.expectedError)
			assert.Empty(t, e.String())
		})
	}
}
