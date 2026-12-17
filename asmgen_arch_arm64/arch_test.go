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

package asmgen_arch_arm64

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
)

func TestArch(t *testing.T) {
	t.Parallel()

	arch := New()
	assert.Equal(t, asmgen.ArchitectureARM64, arch.Arch())
	assert.Equal(t, asmgen.LittleEndian, arch.ByteOrder())
}

func TestJumpIndirectAndJumpTable(t *testing.T) {
	t.Parallel()

	e := asmgen.NewEmitter()
	New().JumpTable(e, " dispatchTable<> ", " R0", "R1 ", " R2 ")
	require.NoError(t, e.Err())
	assert.Equal(t,
		"\tMOVD $dispatchTable<>(SB), R1\n"+
			"\tMOVD (R1)(R0<<3), R2\n"+
			"\tJMP  (R2)\n",
		e.String(),
	)
}

func TestHelpersRejectBlankOperands(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		emit    func(arch *ARM64Arch, e *asmgen.Emitter)
		name    string
		wantErr string
	}{
		{
			name:    "jump indirect without a target",
			emit:    func(arch *ARM64Arch, e *asmgen.Emitter) { arch.JumpIndirect(e, " ") },
			wantErr: "arm64 JumpIndirect requires non-empty operands",
		},
		{
			name:    "jump table without a symbol",
			emit:    func(arch *ARM64Arch, e *asmgen.Emitter) { arch.JumpTable(e, "", "R0", "R1", "R2") },
			wantErr: "arm64 JumpTable requires non-empty operands; operand 1 of 4 is blank",
		},
		{
			name:    "jump table with base equal to index",
			emit:    func(arch *ARM64Arch, e *asmgen.Emitter) { arch.JumpTable(e, "dispatchTable<>", "R0", " R0 ", "R2") },
			wantErr: `arm64 JumpTable requires base "R0" to differ from index "R0"`,
		},
		{
			name:    "branch without a label",
			emit:    func(arch *ARM64Arch, e *asmgen.Emitter) { arch.BranchIf(e, ConditionEqual, "") },
			wantErr: "arm64 branch requires non-empty operands",
		},
		{
			name:    "unconditional branch without a label",
			emit:    func(arch *ARM64Arch, e *asmgen.Emitter) { arch.UnconditionalBranch(e, "") },
			wantErr: "arm64 unconditional branch requires non-empty operands",
		},
		{
			name:    "test and branch without a label",
			emit:    func(arch *ARM64Arch, e *asmgen.Emitter) { arch.TestAndBranchIf(e, "R0", asmgen.TestZero, "") },
			wantErr: "arm64 test-and-branch requires non-empty operands; operand 2 of 2 is blank",
		},
		{
			name:    "test and branch without a register",
			emit:    func(arch *ARM64Arch, e *asmgen.Emitter) { arch.TestAndBranchIf(e, " ", asmgen.TestNonZero, "done") },
			wantErr: "arm64 test-and-branch requires non-empty operands; operand 1 of 2 is blank",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			e := asmgen.NewEmitter()
			testCase.emit(New(), e)
			require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
			assert.ErrorContains(t, e.Err(), testCase.wantErr)
			assert.Empty(t, e.String())
		})
	}
}

func TestBuildConstraint(t *testing.T) {
	t.Parallel()

	arch := New()
	assert.Equal(t, " && arm64", arch.BuildConstraint())
}

func TestMoveRegister(t *testing.T) {
	t.Parallel()

	arch := New()
	e := asmgen.NewEmitter()
	arch.MoveRegister(e, "R3", "R4")

	assert.Equal(t, "\tMOVD R3, R4\n", e.String())
}

func TestLoadImmediate(t *testing.T) {
	t.Parallel()

	arch := New()
	e := asmgen.NewEmitter()
	arch.LoadImmediate(e, "$99", "R5")

	assert.Equal(t, "\tMOVD $99, R5\n", e.String())
}

func TestReturn(t *testing.T) {
	t.Parallel()

	arch := New()
	e := asmgen.NewEmitter()
	arch.Return(e)

	assert.Equal(t, "\tRET\n", e.String())
}

func TestBranchOnCondition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		condition string
		expected  string
	}{
		{name: "LE", condition: "LE", expected: "\tBLE  done\n"},
		{name: "LT", condition: "LT", expected: "\tBLT  done\n"},
		{name: "EQ", condition: "EQ", expected: "\tBEQ  done\n"},
		{name: "NE", condition: "NE", expected: "\tBNE  done\n"},
		{name: "GE", condition: "GE", expected: "\tBGE  done\n"},
		{name: "GT", condition: "GT", expected: "\tBGT  done\n"},
		{name: "unsigned lower", condition: "LO", expected: "\tBLO  done\n"},
		{name: "overflow", condition: "VS", expected: "\tBVS  done\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			arch := New()
			e := asmgen.NewEmitter()
			arch.BranchOnCondition(e, tt.condition, "done")

			assert.Equal(t, tt.expected, e.String())
		})
	}
}

func TestUnconditionalBranch(t *testing.T) {
	t.Parallel()

	arch := New()
	e := asmgen.NewEmitter()
	arch.UnconditionalBranch(e, "loop")

	assert.Equal(t, "\tB    loop\n", e.String())
}

func TestTestAndBranch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		condition string
		expected  string
		wantErr   bool
	}{
		{name: "ZERO", condition: "ZERO", expected: "\tCBZ  R3, skip\n"},
		{name: "NONZERO", condition: "NONZERO", expected: "\tCBNZ R3, skip\n"},
		{name: "unknown condition fails and emits nothing", condition: "zero", expected: "", wantErr: true},
		{name: "empty condition fails and emits nothing", condition: "", expected: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			arch := New()
			e := asmgen.NewEmitter()
			arch.TestAndBranch(e, "R3", tt.condition, "skip")

			assert.Equal(t, tt.expected, e.String())
			if tt.wantErr {
				require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
				return
			}
			require.NoError(t, e.Err())
			typed := asmgen.NewEmitter()
			arch.TestAndBranchIf(typed, "R3", asmgen.TestCondition(tt.condition), "skip")
			assert.Equal(t, tt.expected, typed.String())
		})
	}
}

func TestBranchIfRejectsUnknownConditions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		condition Condition
		expected  string
		wantErr   bool
	}{
		{name: "typed constant", condition: ConditionUnsignedGreater, expected: "\tBHI"},
		{name: "unknown", condition: "XX", wantErr: true},
		{name: "lower case", condition: "eq", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			e := asmgen.NewEmitter()
			New().BranchIf(e, tt.condition, "done")
			if tt.wantErr {
				assert.Empty(t, e.String())
				require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
				assert.ErrorContains(t, e.Err(), string(tt.condition))
				return
			}
			require.NoError(t, e.Err())
			assert.Contains(t, e.String(), tt.expected)
		})
	}
}
