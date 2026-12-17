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

func TestConstructorsAndProperties(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		adapter              *asmgen_arch_ppc64.PPC64Arch
		name                 string
		expectedArchitecture asmgen.Architecture
		expectedByteOrder    asmgen.ByteOrder
		expectedISA          asmgen_arch_ppc64.ISALevel
	}{
		{name: "little-endian default", adapter: asmgen_arch_ppc64.NewLittleEndian(), expectedArchitecture: asmgen.ArchitecturePPC64LE, expectedByteOrder: asmgen.LittleEndian, expectedISA: asmgen_arch_ppc64.ISAPower8},
		{name: "big-endian power9", adapter: asmgen_arch_ppc64.NewBigEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), expectedArchitecture: asmgen.ArchitecturePPC64, expectedByteOrder: asmgen.BigEndian, expectedISA: asmgen_arch_ppc64.ISAPower9},
		{name: "shared power10", adapter: asmgen_arch_ppc64.NewShared(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), expectedArchitecture: asmgen.ArchitecturePPC64X, expectedByteOrder: asmgen.ByteOrderUnknown, expectedISA: asmgen_arch_ppc64.ISAPower10},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expectedArchitecture, testCase.adapter.Arch())
			assert.Equal(t, testCase.expectedByteOrder, testCase.adapter.ByteOrder())
			assert.Equal(t, testCase.expectedISA, testCase.adapter.ISA())
			require.NoError(t, testCase.adapter.Err())
		})
	}
}

func TestInvalidOptionsAreRecorded(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		adapter *asmgen_arch_ppc64.PPC64Arch
		name    string
	}{
		{name: "unknown ISA level", adapter: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISALevel(99)))},
		{name: "nil option", adapter: asmgen_arch_ppc64.NewBigEndian(nil)},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, testCase.adapter.Err(), asmgen.ErrInvalidOption)
			require.ErrorIs(t, testCase.adapter.ValidateHandler(t.Context(), "test", "\tRET\n"), asmgen.ErrInvalidOption)
		})
	}
}

func TestISALevelNames(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		expected string
		level    asmgen_arch_ppc64.ISALevel
	}{
		{level: asmgen_arch_ppc64.ISAPower8, expected: "power8"},
		{level: asmgen_arch_ppc64.ISAPower9, expected: "power9"},
		{level: asmgen_arch_ppc64.ISAPower10, expected: "power10"},
		{level: asmgen_arch_ppc64.ISALevel(99), expected: "unknown"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.expected, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expected, testCase.level.String())
			assert.Equal(t, testCase.expected != "unknown", testCase.level.Valid())
		})
	}
}

func TestBuildConstraintNamesTheISAFeatureTag(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		adapter  *asmgen_arch_ppc64.PPC64Arch
		name     string
		expected string
	}{
		{name: "ppc64le power8", adapter: asmgen_arch_ppc64.NewLittleEndian(), expected: " && ppc64le"},
		{name: "ppc64 power8", adapter: asmgen_arch_ppc64.NewBigEndian(), expected: " && ppc64"},
		{name: "ppc64x power8", adapter: asmgen_arch_ppc64.NewShared(), expected: " && (ppc64 || ppc64le)"},
		{name: "ppc64le power9", adapter: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), expected: " && ppc64le.power9"},
		{name: "ppc64 power10", adapter: asmgen_arch_ppc64.NewBigEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), expected: " && ppc64.power10"},
		{name: "ppc64x power9", adapter: asmgen_arch_ppc64.NewShared(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), expected: " && (ppc64.power9 || ppc64le.power9)"},
		{name: "ppc64x power10", adapter: asmgen_arch_ppc64.NewShared(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), expected: " && (ppc64.power10 || ppc64le.power10)"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expected, testCase.adapter.BuildConstraint())
		})
	}
}

func TestConditionValidity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		condition asmgen_arch_ppc64.Condition
		expected  bool
	}{
		{condition: asmgen_arch_ppc64.ConditionEqual, expected: true},
		{condition: asmgen_arch_ppc64.ConditionNotEqual, expected: true},
		{condition: asmgen_arch_ppc64.ConditionLess, expected: true},
		{condition: asmgen_arch_ppc64.ConditionLessOrEqual, expected: true},
		{condition: asmgen_arch_ppc64.ConditionGreater, expected: true},
		{condition: asmgen_arch_ppc64.ConditionGreaterOrEqual, expected: true},
		{condition: asmgen_arch_ppc64.ConditionOverflow, expected: true},
		{condition: asmgen_arch_ppc64.ConditionNoOverflow, expected: true},
		{condition: "", expected: false},
		{condition: "LO", expected: false},
		{condition: "HI", expected: false},
		{condition: "HS", expected: false},
		{condition: "LS", expected: false},
		{condition: "NZ", expected: false},
	}
	for _, testCase := range testCases {
		t.Run(string(testCase.condition), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expected, testCase.condition.Valid())
		})
	}
}

func TestBasicEmissionMethods(t *testing.T) {
	t.Parallel()

	architecture := asmgen_arch_ppc64.NewLittleEndian()
	emitter := asmgen.NewEmitter()
	architecture.MoveRegister(emitter, "R3", "R4")
	architecture.LoadImmediate(emitter, "$42", "R5")
	architecture.BranchOnCondition(emitter, "EQ", "equal")
	architecture.BranchIf(emitter, asmgen_arch_ppc64.ConditionGreater, "greater")
	architecture.BranchIfConditionRegister(emitter, asmgen_arch_ppc64.ConditionNotEqual, "CR6", "vecDiff")
	architecture.UnconditionalBranch(emitter, "done")
	architecture.TestAndBranch(emitter, "R3", "ZERO", "isZero")
	architecture.TestAndBranchIf(emitter, "R4", asmgen.TestNonZero, "isNonZero")
	architecture.JumpIndirect(emitter, "R6")
	architecture.JumpIndirect(emitter, "R12")
	architecture.JumpTable(emitter, "handlers<>", "R7", "R8", "R9")
	architecture.Return(emitter)

	require.NoError(t, emitter.Err())
	expected := "\tMOVD    R3, R4\n" +
		"\tMOVD    $42, R5\n" +
		"\tBEQ     equal\n" +
		"\tBGT     greater\n" +
		"\tBNE     CR6, vecDiff\n" +
		"\tBR      done\n" +
		"\tCMP     R3, $0\n" +
		"\tBEQ     isZero\n" +
		"\tCMP     R4, $0\n" +
		"\tBNE     isNonZero\n" +
		"\tMOVD    R6, R12\n" +
		"\tMOVD    R12, CTR\n" +
		"\tBR      (CTR)\n" +
		"\tMOVD    R12, CTR\n" +
		"\tBR      (CTR)\n" +
		"\tMOVD    $handlers<>(SB), R8\n" +
		"\tSLD     $3, R7, R9\n" +
		"\tMOVD    (R8)(R9), R9\n" +
		"\tMOVD    R9, R12\n" +
		"\tMOVD    R12, CTR\n" +
		"\tBR      (CTR)\n" +
		"\tRET\n"
	assert.Equal(t, expected, emitter.String())
	require.NoError(t, architecture.ValidateHandler(t.Context(), "test", emitter.String()))
}

func TestEmissionFailuresOnInvalidArguments(t *testing.T) {
	t.Parallel()

	architecture := asmgen_arch_ppc64.NewLittleEndian()
	testCases := []struct {
		call func(e *asmgen.Emitter)
		name string
	}{
		{name: "unknown branch condition", call: func(e *asmgen.Emitter) { architecture.BranchOnCondition(e, "LO", "target") }},
		{name: "condition register field out of range", call: func(e *asmgen.Emitter) {
			architecture.BranchIfConditionRegister(e, asmgen_arch_ppc64.ConditionEqual, "CR8", "target")
		}},
		{name: "condition register field not a register", call: func(e *asmgen.Emitter) {
			architecture.BranchIfConditionRegister(e, asmgen_arch_ppc64.ConditionEqual, "R3", "target")
		}},
		{name: "unknown condition register condition", call: func(e *asmgen.Emitter) {
			architecture.BranchIfConditionRegister(e, asmgen_arch_ppc64.Condition("BAD"), "CR0", "target")
		}},
		{name: "unknown test condition", call: func(e *asmgen.Emitter) { architecture.TestAndBranch(e, "R3", "INVALID", "target") }},
		{name: "blank move source", call: func(e *asmgen.Emitter) { architecture.MoveRegister(e, " ", "R4") }},
		{name: "blank immediate destination", call: func(e *asmgen.Emitter) { architecture.LoadImmediate(e, "$1", "") }},
		{name: "blank branch label", call: func(e *asmgen.Emitter) { architecture.BranchIf(e, asmgen_arch_ppc64.ConditionEqual, "") }},
		{name: "blank condition register label", call: func(e *asmgen.Emitter) {
			architecture.BranchIfConditionRegister(e, asmgen_arch_ppc64.ConditionEqual, "CR0", "")
		}},
		{name: "blank unconditional label", call: func(e *asmgen.Emitter) { architecture.UnconditionalBranch(e, "") }},
		{name: "blank test label", call: func(e *asmgen.Emitter) { architecture.TestAndBranchIf(e, "R3", asmgen.TestZero, "") }},
		{name: "blank test register", call: func(e *asmgen.Emitter) { architecture.TestAndBranchIf(e, " ", asmgen.TestZero, "target") }},
		{name: "blank jump target", call: func(e *asmgen.Emitter) { architecture.JumpIndirect(e, "") }},
		{name: "R0 jump target", call: func(e *asmgen.Emitter) { architecture.JumpIndirect(e, "R0") }},
		{name: "blank table symbol", call: func(e *asmgen.Emitter) { architecture.JumpTable(e, "", "R3", "R4", "R5") }},
		{name: "blank table index", call: func(e *asmgen.Emitter) { architecture.JumpTable(e, "tbl<>", "", "R4", "R5") }},
		{name: "R0 table base", call: func(e *asmgen.Emitter) { architecture.JumpTable(e, "tbl<>", "R3", "R0", "R4") }},
		{name: "R0 table target", call: func(e *asmgen.Emitter) { architecture.JumpTable(e, "tbl<>", "R3", "R4", "R0") }},
		{name: "R12 table base", call: func(e *asmgen.Emitter) { architecture.JumpTable(e, "tbl<>", "R3", "R12", "R4") }},
		{name: "R12 table index", call: func(e *asmgen.Emitter) { architecture.JumpTable(e, "tbl<>", "R12", "R4", "R5") }},
		{name: "table base equals index", call: func(e *asmgen.Emitter) { architecture.JumpTable(e, "tbl<>", "R3", "R3", "R4") }},
		{name: "table base equals target", call: func(e *asmgen.Emitter) { architecture.JumpTable(e, "tbl<>", "R3", "R4", "R4") }},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			emitter := asmgen.NewEmitter()
			testCase.call(emitter)
			require.ErrorIs(t, emitter.Err(), asmgen.ErrHandlerEmission)
			assert.Empty(t, emitter.String())
		})
	}
}
