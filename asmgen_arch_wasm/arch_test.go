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
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmast/wasmtree"
	"piko.sh/asmgen"
)

func TestValidateHandlerAcceptsSoundBodies(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
	}{
		{name: "empty body", body: ""},
		{name: "comments, labels and includes are ignored", body: "// note\nloop:\n#define X 1\n\tRET\n"},
		{name: "call at the top level", body: "\tBlock\n\tEnd\n\tCALL f(SB)\n\tRET\n"},
		{name: "nested scopes with in-range branches", body: "\tBlock\n\tLoop\n\tBrIf $1\n\tBr $0\n\tEnd\n\tEnd\n"},
		{name: "if with one else", body: "\tIf\n\tNop\n\tElse\n\tNop\n\tEnd\n"},
		{name: "two-operand lane and store forms", body: "\tF64x2ExtractLane $0, $1\n\tV128Store $0, $16\n\tI8x16ExtractLaneU\t$0, $3\n"},
		{name: "float literals", body: "\tF64Const $(0.0)\n\tF32Const $1.5\n"},
		{name: "v128 constant with both halves", body: "\tV128Const $0x0706050403020100, $-1\n"},
		{name: "integer lane arithmetic", body: "\tI16x8Mul\n\tI32x4MinU\n\tI8x16AddSatU\n\tI64x2ShrS\n\tV128Bitselect\n"},
		{name: "integer compares and conversions", body: "\tI64x2LtS\n\tI8x16NarrowI16x8U\n\tI32x4ExtendHighI16x8S\n\tF32x4ConvertI32x4S\n"},
		{name: "narrow lane extracts", body: "\tI8x16ExtractLaneU $0, $15\n\tI16x8ExtractLaneS $0, $7\n\tI16x8ReplaceLane $0, $1\n"},
		{name: "branch to the label of an open block", body: "done:\n\tBlock\n\tBr done\n\tEnd\n"},
		{name: "loads and stores with offsets", body: "\tI64Load $0\n\tF64Load $0x10\n\tI32Store8 $4294967295\n\tV128Load $32\n"},
		{name: "argument and register operands", body: "\tI64Load a_base+0(FP)\n\tI32Store16 r+8(FP)\n\tI64Load 8(R1)\n"},
		{name: "new sign extension loads", body: "\tI64Load16S $2\n\tI64Load16U $2\n\tI64Store16 $2\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, New().ValidateHandler(t.Context(), "kernel", testCase.body))
		})
	}
}

func TestValidateHandlerRejectsStructuralMistakes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		body    string
		wantErr string
	}{
		{name: "end without a scope", body: "\tEnd\n", wantErr: "line 1: End with no open Block, Loop or If"},
		{name: "scope never closed", body: "\tRET\n\tLoop\n", wantErr: "line 2: Loop is never closed with End"},
		{name: "else outside if", body: "\tBlock\n\tElse\n\tEnd\n", wantErr: "line 2: Else outside an If"},
		{name: "second else", body: "\tIf\n\tElse\n\tElse\n\tEnd\n", wantErr: "line 3: second Else for the If opened at line 1"},
		{name: "call inside a loop", body: "\tLoop\n\tCALL f(SB)\n\tEnd\n", wantErr: "line 2: CALL inside the Loop opened at line 1"},
		{name: "branch escaping the body", body: "\tBlock\n\tBrIf $1\n\tEnd\n", wantErr: "line 2: BrIf $1 escapes the 1 enclosing scope(s)"},
		{name: "branch at the top level", body: "\tBr $0\n", wantErr: "line 1: Br $0 escapes the 0 enclosing scope(s)"},
		{name: "malformed branch depth", body: "\tBlock\n\tBr $x\n\tEnd\n", wantErr: `line 2: Br depth "$x" is not a non-negative integer`},
		{name: "branch table", body: "\tBrTable $0, $1\n", wantErr: "line 1: BrTable cannot be written in a .s file"},
		{name: "one-operand lane extract", body: "\tF64x2ExtractLane $1\n", wantErr: "line 1: F64x2ExtractLane needs two operands"},
		{name: "one-operand replace lane", body: "\tI32x4ReplaceLane $2\n", wantErr: "line 1: I32x4ReplaceLane needs two operands"},
		{name: "one-operand v128 store", body: "\tV128Store $16\n", wantErr: "line 1: V128Store needs two operands"},
		{name: "splat load", body: "\tV128Load64Splat $0\n", wantErr: "line 1: V128Load64Splat is encoded without its immediates"},
		{name: "shuffle", body: "\tI8x16Shuffle16\n", wantErr: "use I8x16Swizzle with a V128Const index table"},
		{name: "one-operand v128 constant", body: "\tV128Const $1\n", wantErr: "line 1: V128Const needs two operands"},
		{name: "hexadecimal float constant", body: "\tF64Const $0x10\n", wantErr: "line 1: F64Const $0x10 is an integer literal"},
		{name: "octal float constant", body: "\tF32Const $0o7\n", wantErr: "line 1: F32Const $0o7 is an integer literal"},
		{name: "load without an offset", body: "\tI64Load\n", wantErr: "line 1: I64Load needs exactly one offset operand"},
		{name: "store without an offset", body: "\tF64Store\n", wantErr: "line 1: F64Store needs exactly one offset operand"},
		{name: "load with two offsets", body: "\tI32Load $0, $4\n", wantErr: "line 1: I32Load needs exactly one offset operand"},
		{name: "negative load offset", body: "\tI64Load $-8\n", wantErr: "line 1: I64Load offset $-8 is not an integer from 0 to 4294967295"},
		{name: "negative register offset", body: "\tI64Load -8(R1)\n", wantErr: "line 1: I64Load offset -8(R1) is negative"},
		{name: "offset beyond 32 bits", body: "\tI32Store $0x100000000\n", wantErr: "line 1: I32Store offset $0x100000000 is not an integer"},
		{name: "malformed offset", body: "\tI32Load $x\n", wantErr: "line 1: I32Load offset $x is not an integer"},
		{name: "negative v128 store offset", body: "\tV128Store $0, $-16\n", wantErr: "line 1: V128Store offset $-16 is not an integer"},
		{name: "one-operand narrow extract", body: "\tI8x16ExtractLaneS $3\n", wantErr: "line 1: I8x16ExtractLaneS needs two operands"},
		{name: "lane load", body: "\tV128Load32Lane $0\n", wantErr: "line 1: V128Load32Lane is encoded without its immediates"},
		{name: "integer float constant", body: "\tF64Const $0\n", wantErr: "line 1: F64Const $0 is an integer literal (the assembler panics); write $(0.0)"},
		{name: "parenthesised integer float constant", body: "\tF64Const $(0)\n", wantErr: "line 1: F64Const $(0) is an integer literal (the assembler panics); write $(0.0)"},
		{name: "unsigned 64-bit integer float constant", body: "\tF64Const $0xffffffffffffffff\n", wantErr: "line 1: F64Const $0xffffffffffffffff is an integer literal"},
		{name: "hexadecimal float constant suggests no decimal", body: "\tF64Const $0x3ff0000000000000\n", wantErr: "is an integer literal (the assembler panics); write a float literal such as $(1.0)"},
		{name: "negative integer float constant", body: "\tF64Const $-1\n", wantErr: "line 1: F64Const $-1 is an integer literal (the assembler panics); write $(-1.0)"},
		{name: "branch to an unknown label", body: "\tBr done\n", wantErr: "line 1: branch to unknown label done"},
		{name: "branch to a label not on a block", body: "\tBlock\ndone:\n\tBr done\n\tEnd\n", wantErr: "line 3: label not at block: done"},
		{name: "two functions in one body", body: "\tRET\nTEXT ·other(SB), $0\n\tRET\n", wantErr: "handler body resolves to 2 wasm functions"},
		{name: "float constant without operand", body: "\tF32Const\n", wantErr: "line 1: F32Const takes exactly one operand"},
		{name: "inline label call inside loop", body: "\tLoop\nloop:CALL f(SB)\n\tEnd\n", wantErr: "line 2: CALL inside the Loop opened at line 1"},
		{name: "semicolon separated call inside loop", body: "\tLoop; CALL f(SB); End\n", wantErr: "line 1: CALL inside the Loop opened at line 1"},
		{name: "block comment ignored while catching later error", body: "\t/* Block */\n\tEnd\n", wantErr: "line 2: End with no open Block, Loop or If"},
		{name: "line comment with block start does not hide call", body: "\tLoop\n\t// /* note\n\tCALL f(SB)\n\tEnd\n", wantErr: "line 3: CALL inside the Loop opened at line 1"},
		{name: "branch missing operand", body: "\tBlock\n\tBr\n\tEnd\n", wantErr: "line 2: Br takes exactly one branch target operand"},
		{name: "hex branch depth escaping scope", body: "\tBlock\n\tBr $0x1\n\tEnd\n", wantErr: "line 2: Br $1 escapes the 1 enclosing scope(s)"},
		{name: "negative frame pointer offset", body: "\tI64Load a-8(FP)\n", wantErr: "line 1: I64Load offset a-8(FP) is negative"},
		{name: "register offset beyond 32 bits", body: "\tI64Load 4294967296(R1)\n", wantErr: "line 1: I64Load offset 4294967296(R1) is not an integer from 0 to 4294967295"},
		{name: "v128 store non-zero first operand", body: "\tV128Store $1, $16\n", wantErr: "line 1: V128Store first operand $1 must be $0"},
		{name: "lane extract non-zero first operand", body: "\tF64x2ExtractLane $1, $0\n", wantErr: "line 1: F64x2ExtractLane first operand $1 must be $0"},
		{name: "lane extract out of bounds", body: "\tF64x2ExtractLane $0, $2\n", wantErr: "line 1: F64x2ExtractLane lane $2 is outside [0, 1]"},
		{name: "byte lane replace out of bounds", body: "\tI8x16ReplaceLane $0, $16\n", wantErr: "line 1: I8x16ReplaceLane lane $16 is outside [0, 15]"},
		{name: "constant expression branch depth escaping scope", body: "\tBlock\n\tBr $(0+1)\n\tEnd\n", wantErr: "line 2: Br $1 escapes the 1 enclosing scope(s)"},
		{name: "macro-expanded out-of-bounds lane", body: "#define LANE 16\n\tI8x16ReplaceLane $0, $LANE\n", wantErr: "line 2: I8x16ReplaceLane lane"},
		{name: "unresolved include hiding a splat load", body: "#include \"go_asm_extra.h\"\n\tV128Load8Splat $0\n", wantErr: "line 1: #include"},
		{name: "host include is not opened", body: "\tI32Const $1\n#include \"/etc/passwd\"\n\tDrop\n", wantErr: "line 2: #include"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorContains(t, New().ValidateHandler(t.Context(), "kernel", testCase.body), testCase.wantErr)
		})
	}
}

func TestValidateHandlerBoundsItsWork(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		body    string
		wantErr string
	}{
		{
			name:    "blocks nested beyond the limit",
			body:    strings.Repeat("\tBlock\n", wasmtree.DefaultMaximumNesting+1),
			wantErr: "blocks nest deeper than 65536 levels",
		},
		{
			name:    "problems beyond the cap are counted",
			body:    strings.Repeat("\tV128Load8Splat $0\n", 150),
			wantErr: "and 50 more problems",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := New().ValidateHandler(t.Context(), "kernel", testCase.body)
			require.ErrorIs(t, err, asmgen.ErrHandlerValidation)
			assert.ErrorContains(t, err, testCase.wantErr)
		})
	}
}

func TestValidateHandlerStopsWhenCancelled(t *testing.T) {
	t.Parallel()

	cause := errors.New("caller gave up")
	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(cause)
	err := New().ValidateHandler(ctx, "kernel", "\tI32Const $1\n\tDrop\n")
	require.ErrorIs(t, err, asmgen.ErrCancelled)
	assert.ErrorIs(t, err, cause)
}

func TestWasmArchIdentity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		got      string
		expected string
	}{
		{name: "architecture", got: string(New().Arch()), expected: string(asmgen.ArchitectureWASM)},
		{name: "byte order", got: New().ByteOrder().String(), expected: asmgen.LittleEndian.String()},
		{name: "build constraint", got: New().BuildConstraint(), expected: " && wasm"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expected, testCase.got)
		})
	}
}
