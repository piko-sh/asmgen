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

package bodyast_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmast/asmast_arch_ppc64"
	"piko.sh/asmast/ast"
	"piko.sh/asmast/diag"
	"piko.sh/asmast/source"
	"piko.sh/asmgen"
	"piko.sh/asmgen/internal/bodyast"
)

func TestParseAndLineNumbers(t *testing.T) {
	t.Parallel()

	body := "// header comment\n\tMOVD $16, R3\n\tRET"
	file, err := bodyast.Parse(t.Context(), "ppc64le", body)
	require.NoError(t, err)

	statements := bodyast.Statements(file)
	require.Len(t, statements, 2)
	assert.Equal(t, 2, bodyast.Line(file, statements[0]))
	assert.Equal(t, 3, bodyast.Line(file, statements[1]))

	instruction, ok := statements[0].(*ast.Instruction)
	require.True(t, ok)
	signed, ok := bodyast.ImmediateInt64(instruction.Operands[0])
	require.True(t, ok)
	assert.Equal(t, int64(16), signed)

	unsigned, ok := bodyast.ImmediateUint64(instruction.Operands[0])
	require.True(t, ok)
	assert.Equal(t, uint64(16), unsigned)

	assert.Nil(t, bodyast.Statements(nil))
	assert.Equal(t, 1, bodyast.Line(nil, nil))
}

func TestSignedBitConversion(t *testing.T) {
	t.Parallel()

	assert.Equal(t, int64(0), bodyast.Signed(0))
	assert.Equal(t, int64(math.MaxInt64), bodyast.Signed(math.MaxInt64))
	assert.Equal(t, int64(-1), bodyast.Signed(math.MaxUint64))
	assert.Equal(t, int64(math.MinInt64), bodyast.Signed(1<<63))
	assert.Equal(t, int64(-2), bodyast.Signed(math.MaxUint64-1))
	assert.Equal(t, int64(math.MinInt64+1), bodyast.Signed(1<<63+1))
}

func TestRegisterInBankAndOperandRegisters(t *testing.T) {
	t.Parallel()

	tables := asmast_arch_ppc64.NewPPC64LE().Rules().Tables

	index, ok := bodyast.RegisterInBank(tables, "VS63", "VS", "VS0", 64)
	require.True(t, ok)
	assert.Equal(t, 63, index)

	_, ok = bodyast.RegisterInBank(tables, "g", "R", "R0", 32)
	assert.False(t, ok)

	_, ok = bodyast.RegisterInBank(tables, "VS32", "V", "V0", 32)
	assert.False(t, ok)

	_, ok = bodyast.RegisterInBank(nil, "R0", "R", "R0", 32)
	assert.False(t, ok)

	file, err := bodyast.Parse(t.Context(), "ppc64le", "\tMOVD (R3)(R4), R5\n")
	require.NoError(t, err)
	instruction, ok := bodyast.Statements(file)[0].(*ast.Instruction)
	require.True(t, ok)

	var seen []string
	for _, operand := range instruction.Operands {
		bodyast.OperandRegisters(file, operand, func(reference ast.RegisterReference) {
			seen = append(seen, reference.Name)
		})
	}
	assert.Equal(t, []string{"R3", "R4", "R5"}, seen)

	_, ok = bodyast.ImmediateInt64(instruction.Operands[1])
	assert.False(t, ok)
	_, ok = bodyast.ImmediateUint64(instruction.Operands[1])
	assert.False(t, ok)
	assert.Equal(t, "R5", bodyast.BareName(file, instruction.Operands[1]))
	assert.Empty(t, bodyast.BareName(file, instruction.Operands[0]))

	_, ok = bodyast.RegisterInBank(tables, "UNKNOWN", "U", "R0", 32)
	assert.False(t, ok)
	_, ok = bodyast.RegisterInBank(tables, "R3", "R", "NOBASE", 32)
	assert.False(t, ok)
}

func TestBareNameAndBadOperandIdentifiers(t *testing.T) {
	t.Parallel()

	file, err := bodyast.Parse(t.Context(), "s390x", "\tMOVD 0(R13), SP\n")
	require.NoError(t, err)
	instruction, ok := bodyast.Statements(file)[0].(*ast.Instruction)
	require.True(t, ok)
	require.Len(t, instruction.Operands, 2)

	assert.Equal(t, "SP", bodyast.BareName(file, instruction.Operands[1]))

	var seen []string
	for _, operand := range instruction.Operands {
		bodyast.OperandRegisters(file, operand, func(reference ast.RegisterReference) {
			seen = append(seen, reference.Name)
		})
	}
	assert.Equal(t, []string{"R13", "SP"}, seen)

	armFile, err := bodyast.Parse(t.Context(), "arm", "\tMULLU R1, (R2, R3)\n\tMOVW R4<<1(R5), R6\n")
	require.NoError(t, err)
	var armRegisters []string
	for _, statement := range bodyast.Statements(armFile) {
		instruction, isInstruction := statement.(*ast.Instruction)
		require.True(t, isInstruction)
		for _, operand := range instruction.Operands {
			bodyast.OperandRegisters(armFile, operand, func(reference ast.RegisterReference) {
				armRegisters = append(armRegisters, reference.Name)
			})
		}
	}
	assert.Equal(t, []string{"R1", "R2", "R3", "R4", "R5", "R6"}, armRegisters)

	arm64File, err := bodyast.Parse(t.Context(), "arm64", "\tADD R1.UXTW<<2, R2, R3\n")
	require.NoError(t, err)
	var arm64Registers []string
	arm64Instruction, ok := bodyast.Statements(arm64File)[0].(*ast.Instruction)
	require.True(t, ok)
	for _, operand := range arm64Instruction.Operands {
		bodyast.OperandRegisters(arm64File, operand, func(reference ast.RegisterReference) {
			arm64Registers = append(arm64Registers, reference.Name)
		})
	}
	assert.Equal(t, []string{"R1", "R2", "R3"}, arm64Registers)
}

func TestParseReportsErrorDiagnosticsAndInvalidInput(t *testing.T) {
	t.Parallel()

	cause := errors.New("validation abandoned")
	cancelled, cancel := context.WithCancelCause(context.Background())
	cancel(cause)

	testCases := []struct {
		ctx      context.Context
		wantIs   error
		name     string
		goarch   string
		body     string
		contains string
	}{
		{
			name:     "unresolved include",
			goarch:   "wasm",
			body:     "#include \"go_asm_extra.h\"\n\tV128Load8Splat $0\n",
			wantIs:   asmgen.ErrHandlerValidation,
			contains: "line 1: #include",
		},
		{
			name:     "host include is not opened",
			goarch:   "ppc64le",
			body:     "\tMOVD $1, R3\n#include \"/etc/passwd\"\n\tRET\n",
			wantIs:   asmgen.ErrHandlerValidation,
			contains: "line 2: #include",
		},
		{
			name:     "unknown goarch",
			goarch:   "nope",
			body:     "\tRET\n",
			wantIs:   asmgen.ErrHandlerValidation,
			contains: "unknown architecture",
		},
		{
			name:     "cancelled context",
			ctx:      cancelled,
			goarch:   "ppc64le",
			body:     "\tRET\n",
			wantIs:   asmgen.ErrCancelled,
			contains: "validation abandoned",
		},
		{
			name:     "oversized body",
			goarch:   "ppc64le",
			body:     strings.Repeat("\n", 16<<20+1),
			wantIs:   asmgen.ErrHandlerValidation,
			contains: "limit 16777216",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := testCase.ctx
			if ctx == nil {
				ctx = t.Context()
			}
			file, err := bodyast.Parse(ctx, testCase.goarch, testCase.body)
			require.ErrorIs(t, err, testCase.wantIs)
			assert.ErrorContains(t, err, testCase.contains)
			assert.Nil(t, file)
		})
	}

	_, err := bodyast.Parse(cancelled, "ppc64le", "\tRET\n")
	require.ErrorIs(t, err, cause)
}

func TestParseAcceptsBundledIncludesAndWarnings(t *testing.T) {
	t.Parallel()

	file, err := bodyast.Parse(t.Context(), "ppc64le", "#include \"textflag.h\"\n\tMOVD $1, R3\n\tBOGUS R1\n")
	require.NoError(t, err)
	assert.Len(t, bodyast.Statements(file), 2)
}

func TestProblemsCapsAndSummarises(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		reports       int
		expectedKept  int
		expectSummary bool
	}{
		{name: "none", reports: 0, expectedKept: 0},
		{name: "below the cap", reports: 3, expectedKept: 3},
		{name: "at the cap", reports: 100, expectedKept: 100},
		{name: "beyond the cap", reports: 105, expectedKept: 100, expectSummary: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var problems bodyast.Problems
			for index := range testCase.reports {
				problems.Report(index+1, "problem %d", index+1)
			}
			assert.Equal(t, testCase.reports, problems.Len())
			err := problems.Err()
			if testCase.reports == 0 {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, asmgen.ErrHandlerValidation)
			assert.ErrorContains(t, err, "line 1: problem 1")
			assert.ErrorContains(t, err, fmt.Sprintf("line %d: problem %d", testCase.expectedKept, testCase.expectedKept))
			assert.NotContains(t, err.Error(), fmt.Sprintf("problem %d\n", testCase.expectedKept+1))
			if testCase.expectSummary {
				assert.ErrorContains(t, err, fmt.Sprintf("and %d more problems", testCase.reports-testCase.expectedKept))
				return
			}
			assert.NotContains(t, err.Error(), "more problems")
		})
	}
}

func TestProblemsReportOnlyErrorDiagnostics(t *testing.T) {
	t.Parallel()

	file := source.NewFile("handler.s", []byte("l1\nl2\nl3\nl4\n"))
	location := func(line int) source.Location {
		offset := (line - 1) * len("l1\n")
		return source.Location{File: file, Span: source.Span{Start: offset, End: offset}}
	}
	diagnostics := diag.List{
		{Location: location(3), Code: "ASM200", Message: "broken include", Related: nil, Severity: diag.SeverityError, Stage: diag.StagePreprocess},
		{Location: location(4), Code: "ASM300", Message: "tolerated syntax", Related: nil, Severity: diag.SeverityWarning, Stage: diag.StageParse},
		{Location: location(1), Code: "ASM400", Message: "header problem", Related: nil, Severity: diag.SeverityError, Stage: diag.StageStructure},
	}

	var problems bodyast.Problems
	problems.ReportDiagnostics(diagnostics)

	require.Equal(t, 2, problems.Len())
	err := problems.Err()
	assert.ErrorContains(t, err, "line 2: broken include")
	assert.ErrorContains(t, err, "line 1: header problem")
	assert.NotContains(t, err.Error(), "tolerated syntax")
	assert.Equal(t, 2, bodyast.DiagnosticLine(diagnostics[0]))
	assert.Equal(t, 1, bodyast.DiagnosticLine(diagnostics[2]))
}

func TestEachStatementVisitsLinesAndStopsWhenCancelled(t *testing.T) {
	t.Parallel()

	file, err := bodyast.Parse(t.Context(), "ppc64le", "\tMOVD $1, R3\n\n\tRET\n")
	require.NoError(t, err)

	var lines []int
	require.NoError(t, bodyast.EachStatement(t.Context(), file, func(line int, _ ast.Statement) {
		lines = append(lines, line)
	}))
	assert.Equal(t, []int{1, 3}, lines)

	cause := errors.New("stop walking")
	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(cause)
	visited := 0
	err = bodyast.EachStatement(ctx, file, func(int, ast.Statement) { visited++ })
	require.ErrorIs(t, err, asmgen.ErrCancelled)
	require.ErrorIs(t, err, cause)
	assert.Zero(t, visited)

	require.NoError(t, bodyast.CheckCancelled(t.Context()))
	require.ErrorIs(t, bodyast.CheckCancelled(ctx), cause)
}

func TestEachStatementChecksCancellationPeriodically(t *testing.T) {
	t.Parallel()

	file, err := bodyast.Parse(t.Context(), "ppc64le", strings.Repeat("\tMOVD R1, R2\n", 200))
	require.NoError(t, err)

	ctx, cancel := context.WithCancelCause(t.Context())
	cause := errors.New("cancelled mid-walk")
	visited := 0
	err = bodyast.EachStatement(ctx, file, func(int, ast.Statement) {
		visited++
		if visited == 10 {
			cancel(cause)
		}
	})
	require.ErrorIs(t, err, asmgen.ErrCancelled)
	require.ErrorIs(t, err, cause)
	assert.Less(t, visited, 200)
}

func TestOperandHelpers(t *testing.T) {
	t.Parallel()

	file, err := bodyast.Parse(t.Context(), "ppc64le", "\tADD $8, R3, R4\n\tMOVD 16(R5), R6\n\tMOVD 8, R7\n")
	require.NoError(t, err)
	statements := bodyast.Statements(file)
	require.Len(t, statements, 3)
	add, ok := statements[0].(*ast.Instruction)
	require.True(t, ok)
	load, ok := statements[1].(*ast.Instruction)
	require.True(t, ok)

	assert.True(t, bodyast.IsImmediate(add.Operands[0]))
	assert.False(t, bodyast.IsImmediate(add.Operands[1]))
	assert.Empty(t, bodyast.RegisterName(add.Operands[0]))
	assert.Equal(t, "R3", bodyast.RegisterName(add.Operands[1]))
	assert.Empty(t, bodyast.RegisterName(load.Operands[0]))

	assert.True(t, bodyast.OperandsReferenceRegister(file, load.Operands, "R5"))
	assert.True(t, bodyast.OperandsReferenceRegister(file, load.Operands, "R6"))
	assert.False(t, bodyast.OperandsReferenceRegister(file, load.Operands, "R3"))
	assert.False(t, bodyast.OperandsReferenceRegister(file, nil, "R3"))
}
