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

package asmgen_arch_amd64

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
)

func TestArch(t *testing.T) {
	t.Parallel()

	arch := New()
	assert.Equal(t, asmgen.ArchitectureAMD64, arch.Arch())
	assert.Equal(t, asmgen.LittleEndian, arch.ByteOrder())
}

func TestJumpIndirectAndJumpTable(t *testing.T) {
	t.Parallel()

	e := asmgen.NewEmitter()
	New().JumpTable(e, " dispatchTable<> ", " AX", "BX ", " CX ")
	require.NoError(t, e.Err())
	assert.Equal(t,
		"\tLEAQ    dispatchTable<>(SB), BX\n"+
			"\tMOVQ    (BX)(AX*8), CX\n"+
			"\tJMP     CX\n",
		e.String(),
	)
}

func TestHelpersRejectBlankOperands(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		emit    func(arch *AMD64Arch, e *asmgen.Emitter)
		name    string
		wantErr string
	}{
		{
			name:    "jump indirect without a target",
			emit:    func(arch *AMD64Arch, e *asmgen.Emitter) { arch.JumpIndirect(e, " ") },
			wantErr: "amd64 JumpIndirect requires non-empty operands",
		},
		{
			name:    "jump table without a symbol",
			emit:    func(arch *AMD64Arch, e *asmgen.Emitter) { arch.JumpTable(e, "", "AX", "BX", "CX") },
			wantErr: "amd64 JumpTable requires non-empty operands; operand 1 of 4 is blank",
		},
		{
			name:    "jump table with base equal to index",
			emit:    func(arch *AMD64Arch, e *asmgen.Emitter) { arch.JumpTable(e, "dispatchTable<>", "AX", " AX ", "CX") },
			wantErr: `amd64 JumpTable requires base "AX" to differ from index "AX"`,
		},
		{
			name:    "branch without a label",
			emit:    func(arch *AMD64Arch, e *asmgen.Emitter) { arch.BranchIf(e, ConditionEqual, "") },
			wantErr: "amd64 branch requires non-empty operands",
		},
		{
			name:    "unconditional branch without a label",
			emit:    func(arch *AMD64Arch, e *asmgen.Emitter) { arch.UnconditionalBranch(e, "") },
			wantErr: "amd64 unconditional branch requires non-empty operands",
		},
		{
			name:    "test and branch without a label",
			emit:    func(arch *AMD64Arch, e *asmgen.Emitter) { arch.TestAndBranchIf(e, "AX", asmgen.TestZero, "") },
			wantErr: "amd64 test-and-branch requires non-empty operands; operand 2 of 2 is blank",
		},
		{
			name:    "test and branch without a register",
			emit:    func(arch *AMD64Arch, e *asmgen.Emitter) { arch.TestAndBranchIf(e, " ", asmgen.TestNonZero, "done") },
			wantErr: "amd64 test-and-branch requires non-empty operands; operand 1 of 2 is blank",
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
	assert.Equal(t, " && amd64", arch.BuildConstraint())
}

func TestMoveRegister(t *testing.T) {
	t.Parallel()

	arch := New()
	e := asmgen.NewEmitter()
	arch.MoveRegister(e, "AX", "BX")

	assert.Equal(t, "\tMOVQ    AX, BX\n", e.String())
}

func TestLoadImmediate(t *testing.T) {
	t.Parallel()

	arch := New()
	e := asmgen.NewEmitter()
	arch.LoadImmediate(e, "$42", "CX")

	assert.Equal(t, "\tMOVQ    $42, CX\n", e.String())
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
		{name: "LE", condition: "LE", expected: "\tJLE     done\n"},
		{name: "LT", condition: "LT", expected: "\tJLT     done\n"},
		{name: "EQ", condition: "EQ", expected: "\tJEQ     done\n"},
		{name: "NE", condition: "NE", expected: "\tJNE     done\n"},
		{name: "GE", condition: "GE", expected: "\tJGE     done\n"},
		{name: "GT", condition: "GT", expected: "\tJGT     done\n"},
		{name: "alternate spelling", condition: "Z", expected: "\tJZ      done\n"},
		{name: "unsigned alternate", condition: "HS", expected: "\tJHS     done\n"},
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

	assert.Equal(t, "\tJMP     loop\n", e.String())
}

func TestTestAndBranch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		condition string
		expected  string
		wantErr   bool
	}{
		{name: "ZERO", condition: "ZERO", expected: "\tTESTQ   AX, AX\n\tJZ      skip\n"},
		{name: "NONZERO", condition: "NONZERO", expected: "\tTESTQ   AX, AX\n\tJNZ     skip\n"},
		{name: "unknown condition fails and emits nothing", condition: "zero", expected: "", wantErr: true},
		{name: "empty condition fails and emits nothing", condition: "", expected: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			arch := New()
			e := asmgen.NewEmitter()
			arch.TestAndBranch(e, "AX", tt.condition, "skip")

			assert.Equal(t, tt.expected, e.String())
			if tt.wantErr {
				require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
				return
			}
			require.NoError(t, e.Err())
			typed := asmgen.NewEmitter()
			arch.TestAndBranchIf(typed, "AX", asmgen.TestCondition(tt.condition), "skip")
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
		{name: "typed constant", condition: ConditionUnsignedGreater, expected: "\tJHI"},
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
