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
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_s390x"
)

func TestConstructorsAndProperties(t *testing.T) {
	t.Parallel()

	z13 := asmgen_arch_s390x.New()
	assert.Equal(t, asmgen.ArchitectureS390X, z13.Arch())
	assert.Equal(t, asmgen.BigEndian, z13.ByteOrder())
	assert.Equal(t, " && s390x", z13.BuildConstraint())
	assert.Equal(t, asmgen_arch_s390x.FeatureZ13VX, z13.FeatureLevel())
	require.NoError(t, z13.Err())

	z15 := asmgen_arch_s390x.New(asmgen_arch_s390x.WithFeatureLevel(asmgen_arch_s390x.FeatureZ15VXE2))
	assert.Equal(t, asmgen_arch_s390x.FeatureZ15VXE2, z15.FeatureLevel())
	require.NoError(t, z15.Err())

	assert.Equal(t, "z13-vx", asmgen_arch_s390x.FeatureZ13VX.String())
	assert.Equal(t, "z14-vxe", asmgen_arch_s390x.FeatureZ14VXE.String())
	assert.Equal(t, "z15-vxe2", asmgen_arch_s390x.FeatureZ15VXE2.String())

	invalid := asmgen_arch_s390x.FeatureLevel(99)
	assert.False(t, invalid.Valid())
	assert.Equal(t, "unknown", invalid.String())
	badFeature := asmgen_arch_s390x.New(asmgen_arch_s390x.WithFeatureLevel(invalid))
	require.ErrorIs(t, badFeature.Err(), asmgen.ErrInvalidOption)
	require.ErrorIs(t, badFeature.ValidateHandler(t.Context(), "test", "\tRET\n"), asmgen.ErrInvalidOption)

	nilOption := asmgen_arch_s390x.New(nil)
	require.ErrorIs(t, nilOption.Err(), asmgen.ErrInvalidOption)
}

func TestConditionValidity(t *testing.T) {
	t.Parallel()

	valid := []asmgen_arch_s390x.Condition{
		asmgen_arch_s390x.ConditionEqual,
		asmgen_arch_s390x.ConditionNotEqual,
		asmgen_arch_s390x.ConditionLess,
		asmgen_arch_s390x.ConditionLessOrEqual,
		asmgen_arch_s390x.ConditionGreater,
		asmgen_arch_s390x.ConditionGreaterOrEqual,
		asmgen_arch_s390x.ConditionLessOrUnordered,
		asmgen_arch_s390x.ConditionLessOrEqualOrUnordered,
		asmgen_arch_s390x.ConditionOverflow,
		asmgen_arch_s390x.ConditionOrdered,
	}
	for _, condition := range valid {
		assert.True(t, condition.Valid(), string(condition))
	}
	for _, invalid := range []asmgen_arch_s390x.Condition{"", "VC", "LO", "HI"} {
		assert.False(t, invalid.Valid(), string(invalid))
	}
}

func TestBasicEmissionMethods(t *testing.T) {
	t.Parallel()

	arch := asmgen_arch_s390x.New()
	e := asmgen.NewEmitter()
	arch.MoveRegister(e, "R2", "R3")
	arch.LoadImmediate(e, "$42", "R4")
	arch.BranchOnCondition(e, "EQ", "equal")
	arch.BranchIf(e, asmgen_arch_s390x.ConditionOrdered, "ordered")
	arch.BranchMask(e, 7, "notEqual")
	arch.UnconditionalBranch(e, "done")
	arch.TestAndBranch(e, "R2", "ZERO", "isZero")
	arch.TestAndBranchIf(e, "R3", asmgen.TestNonZero, "isNonZero")
	arch.JumpIndirect(e, "R5")
	arch.JumpTable(e, "handlers<>", "R2", "R6", "R7")
	arch.Return(e)

	require.NoError(t, e.Err())
	expected := "\tMOVD    R2, R3\n" +
		"\tMOVD    $42, R4\n" +
		"\tBEQ     equal\n" +
		"\tBRC     $14, ordered\n" +
		"\tBRC     $7, notEqual\n" +
		"\tBR      done\n" +
		"\tCMPBEQ  R2, $0, isZero\n" +
		"\tCMPBNE  R3, $0, isNonZero\n" +
		"\tBR      (R5)\n" +
		"\tMOVD    $handlers<>(SB), R6\n" +
		"\tSLD     $3, R2, R7\n" +
		"\tMOVD    0(R6)(R7*1), R7\n" +
		"\tBR      (R7)\n" +
		"\tRET\n"
	assert.Equal(t, expected, e.String())
	require.NoError(t, arch.ValidateHandler(t.Context(), "test", e.String()))
}

func TestEmissionFailures(t *testing.T) {
	t.Parallel()

	arch := asmgen_arch_s390x.New()
	cases := []func(e *asmgen.Emitter){
		func(e *asmgen.Emitter) { arch.BranchOnCondition(e, "VC", "bad") },
		func(e *asmgen.Emitter) { arch.BranchIf(e, asmgen_arch_s390x.ConditionEqual, "") },
		func(e *asmgen.Emitter) { arch.BranchMask(e, 0, "bad") },
		func(e *asmgen.Emitter) { arch.BranchMask(e, 16, "bad") },
		func(e *asmgen.Emitter) { arch.BranchMask(e, 14, "") },
		func(e *asmgen.Emitter) { arch.UnconditionalBranch(e, "") },
		func(e *asmgen.Emitter) { arch.TestAndBranch(e, "R2", "BAD", "bad") },
		func(e *asmgen.Emitter) { arch.TestAndBranchIf(e, "R2", asmgen.TestZero, "") },
		func(e *asmgen.Emitter) { arch.JumpIndirect(e, "R0") },
		func(e *asmgen.Emitter) { arch.JumpIndirect(e, " R0 ") },
		func(e *asmgen.Emitter) { arch.JumpTable(e, "", "R2", "R3", "R4") },
		func(e *asmgen.Emitter) { arch.JumpTable(e, "tbl<>", "", "R3", "R4") },
		func(e *asmgen.Emitter) { arch.JumpTable(e, "tbl<>", "R2", "R0", "R3") },
		func(e *asmgen.Emitter) { arch.JumpTable(e, "tbl<>", "R2", "R3", "R0") },
		func(e *asmgen.Emitter) { arch.JumpTable(e, "tbl<>", "R2", "R2", "R3") },
		func(e *asmgen.Emitter) { arch.JumpTable(e, "tbl<>", "R2", "R3", "R3") },
	}
	for _, call := range cases {
		e := asmgen.NewEmitter()
		call(e)
		require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
		assert.Empty(t, e.String())
	}
}
