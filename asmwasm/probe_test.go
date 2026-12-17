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

package asmwasm

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	simdPrefixes = []string{"V128", "I8x16", "I16x8", "I32x4", "I64x2", "F32x4", "F64x2"}
)

func TestAllMnemonicsAssemble(t *testing.T) {
	t.Parallel()

	scalarLines := scalarProbeLines()
	simdLines := simdProbeLines(t)

	probed := map[string]bool{
		RegisterStackPointer: true,
		Return:               true,
	}
	for _, line := range append(append([]string(nil), scalarLines...), simdLines...) {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			probed[fields[0]] = true
		}
	}
	assertAllMnemonicsProbed(t, probed)

	t.Run("scalar", func(t *testing.T) {
		t.Parallel()
		assembleProbe(t, "js", "wasm", scalarLines)
	})
	t.Run("simd", func(t *testing.T) {
		t.Parallel()
		assembleProbe(t, "js", "wasm", simdLines)
	})
}

func simdProbeLines(t *testing.T) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "mnemonics.go", nil, 0)
	require.NoError(t, err)
	var lines []string
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			return true
		}
		mnemonic, err := strconv.Unquote(literal.Value)
		require.NoError(t, err)
		if !hasSIMDPrefix(mnemonic) {
			return true
		}
		lines = append(lines, mnemonic+probeOperands(mnemonic))
		return true
	})
	require.Greater(t, len(lines), 150)
	return lines
}

func scalarProbeLines() []string {
	return []string{
		MoveWord + " R0, R1",
		Call + " ·probe(SB)",
		Get + " " + RegisterStackPointer, Drop,
		I64Const + " $1", Tee + " R0", Set + " R1",
		Block,
		Loop,
		I32Const + " $0", BrIf + " $0",
		I32Const + " $1",
		If,
		Nop,
		Else,
		Br + " $2",
		End,
		End,
		End,
		I32Const + " $1", I32Const + " $2", I32Const + " $1", Select, Drop,
		I32Const + " $0", I32Load + " $0", Drop,
		I32Const + " $0", I64Load + " $0", Drop,
		I32Const + " $0", F32Load + " $0", Drop,
		I32Const + " $0", F64Load + " $0", Drop,
		I32Const + " $0", I32Load8U + " $0", Drop,
		I32Const + " $0", I32Load8S + " $0", Drop,
		I32Const + " $0", I32Load16U + " $0", Drop,
		I32Const + " $0", I32Load16S + " $0", Drop,
		I32Const + " $0", I64Load8U + " $0", Drop,
		I32Const + " $0", I64Load8S + " $0", Drop,
		I32Const + " $0", I64Load16U + " $0", Drop,
		I32Const + " $0", I64Load16S + " $0", Drop,
		I32Const + " $0", I64Load32U + " $0", Drop,
		I32Const + " $0", I64Load32S + " $0", Drop,
		I32Const + " $0", I32Const + " $1", I32Store + " $0",
		I32Const + " $0", I64Const + " $1", I64Store + " $0",
		I32Const + " $0", F32Const + " $(1.0)", F32Store + " $0",
		I32Const + " $0", F64Const + " $(1.0)", F64Store + " $0",
		I32Const + " $0", I32Const + " $1", I32Store8 + " $0",
		I32Const + " $0", I32Const + " $1", I32Store16 + " $0",
		I32Const + " $0", I64Const + " $1", I64Store8 + " $0",
		I32Const + " $0", I64Const + " $1", I64Store16 + " $0",
		I32Const + " $0", I64Const + " $1", I64Store32 + " $0",
		I32Const + " $0", I32Const + " $0", I32Const + " $0", MemoryCopy,
		I32Const + " $0", I32Const + " $0", I32Const + " $0", MemoryFill,
		I32Const + " $1", I32Const + " $2", I32Add,
		I32Const + " $1", I32Sub,
		I32Const + " $2", I32Mul,
		I32Const + " $1", I32DivS,
		I32Const + " $1", I32DivU,
		I32Const + " $1", I32RemS,
		I32Const + " $1", I32RemU,
		I32Const + " $1", I32And,
		I32Const + " $1", I32Or,
		I32Const + " $1", I32Xor,
		I32Const + " $1", I32Shl,
		I32Const + " $1", I32ShrS,
		I32Const + " $1", I32ShrU,
		I32Const + " $1", I32Rotl,
		I32Const + " $1", I32Rotr,
		I32Extend8S, I32Extend16S, I32Popcnt, I32Ctz, I32Clz, I32Eqz,
		I32Const + " $1", I32Eq,
		I32Const + " $1", I32Ne,
		I32Const + " $1", I32LtS,
		I32Const + " $1", I32LtU,
		I32Const + " $1", I32GtS,
		I32Const + " $1", I32GtU,
		I32Const + " $1", I32LeS,
		I32Const + " $1", I32LeU,
		I32Const + " $1", I32GeS,
		I32Const + " $1", I32GeU, Drop,
		I64Const + " $1", I64Const + " $2", I64Add,
		I64Const + " $1", I64Sub,
		I64Const + " $2", I64Mul,
		I64Const + " $1", I64DivS,
		I64Const + " $1", I64DivU,
		I64Const + " $1", I64RemS,
		I64Const + " $1", I64RemU,
		I64Const + " $1", I64And,
		I64Const + " $1", I64Or,
		I64Const + " $1", I64Xor,
		I64Const + " $1", I64Shl,
		I64Const + " $1", I64ShrS,
		I64Const + " $1", I64ShrU,
		I64Const + " $1", I64Rotl,
		I64Const + " $1", I64Rotr,
		I64Extend8S, I64Extend16S, I64Extend32S, I64Popcnt, I64Ctz, I64Clz,
		I64Eqz, Drop,
		I64Const + " $1", I64Const + " $2", I64Eq, Drop,
		I64Const + " $1", I64Const + " $2", I64Ne, Drop,
		I64Const + " $1", I64Const + " $2", I64LtS, Drop,
		I64Const + " $1", I64Const + " $2", I64LtU, Drop,
		I64Const + " $1", I64Const + " $2", I64GtS, Drop,
		I64Const + " $1", I64Const + " $2", I64GtU, Drop,
		I64Const + " $1", I64Const + " $2", I64LeS, Drop,
		I64Const + " $1", I64Const + " $2", I64LeU, Drop,
		I64Const + " $1", I64Const + " $2", I64GeS, Drop,
		I64Const + " $1", I64Const + " $2", I64GeU, Drop,
		F32Const + " $(1.5)", F32Const + " $(2.0)", F32Add,
		F32Const + " $(1.0)", F32Sub,
		F32Const + " $(2.0)", F32Mul,
		F32Const + " $(2.0)", F32Div,
		F32Const + " $(1.0)", F32Min,
		F32Const + " $(1.0)", F32Max,
		F32Sqrt, F32Abs, F32Neg, F32Ceil, F32Floor, F32Trunc, F32Nearest,
		F32Const + " $(-1.0)", F32Copysign,
		I32ReinterpretF32, F32ReinterpretI32,
		F32Const + " $(1.0)", F32Eq, Drop,
		F32Const + " $(1.0)", F32Const + " $(2.0)", F32Ne, Drop,
		F32Const + " $(1.0)", F32Const + " $(2.0)", F32Lt, Drop,
		F32Const + " $(1.0)", F32Const + " $(2.0)", F32Gt, Drop,
		F32Const + " $(1.0)", F32Const + " $(2.0)", F32Le, Drop,
		F32Const + " $(1.0)", F32Const + " $(2.0)", F32Ge, Drop,
		F64Const + " $(1.5)", F64Const + " $(2.0)", F64Add,
		F64Const + " $(1.0)", F64Sub,
		F64Const + " $(2.0)", F64Mul,
		F64Const + " $(2.0)", F64Div,
		F64Const + " $(1.0)", F64Min,
		F64Const + " $(1.0)", F64Max,
		F64Sqrt, F64Abs, F64Neg, F64Ceil, F64Floor, F64Trunc, F64Nearest,
		F64Const + " $(-1.0)", F64Copysign,
		I64ReinterpretF64, F64ReinterpretI64,
		F64Const + " $(1.0)", F64Eq, Drop,
		F64Const + " $(1.0)", F64Const + " $(2.0)", F64Ne, Drop,
		F64Const + " $(1.0)", F64Const + " $(2.0)", F64Lt, Drop,
		F64Const + " $(1.0)", F64Const + " $(2.0)", F64Gt, Drop,
		F64Const + " $(1.0)", F64Const + " $(2.0)", F64Le, Drop,
		F64Const + " $(1.0)", F64Const + " $(2.0)", F64Ge, Drop,
		I64Const + " $1", I32WrapI64, I64ExtendI32U, I32WrapI64, I64ExtendI32S, Drop,
		I64Const + " $1", F64ConvertI64S, Drop,
		I64Const + " $1", F64ConvertI64U, Drop,
		I32Const + " $1", F64ConvertI32S, Drop,
		I32Const + " $1", F64ConvertI32U, Drop,
		I32Const + " $1", F32ConvertI32S, Drop,
		I32Const + " $1", F32ConvertI32U, Drop,
		I64Const + " $1", F32ConvertI64S, Drop,
		I64Const + " $1", F32ConvertI64U, Drop,
		F32Const + " $(1.0)", F64PromoteF32, F32DemoteF64, Drop,
		F64Const + " $(1.0)", I64TruncSatF64S, Drop,
		F64Const + " $(1.0)", I64TruncSatF64U, Drop,
		F32Const + " $(1.0)", I64TruncSatF32S, Drop,
		F32Const + " $(1.0)", I64TruncSatF32U, Drop,
		F64Const + " $(1.0)", I32TruncSatF64S, Drop,
		F64Const + " $(1.0)", I32TruncSatF64U, Drop,
		F32Const + " $(1.0)", I32TruncSatF32S, Drop,
		F32Const + " $(1.0)", I32TruncSatF32U, Drop,
		Block,
		Unreachable,
		End,
	}
}

func assertAllMnemonicsProbed(t *testing.T, probed map[string]bool) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "mnemonics.go", nil, 0)
	require.NoError(t, err)
	for _, declaration := range file.Decls {
		generic, ok := declaration.(*ast.GenDecl)
		if !ok || generic.Tok != token.CONST {
			continue
		}
		for _, spec := range generic.Specs {
			valueSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for index, name := range valueSpec.Names {
				if !name.IsExported() || index >= len(valueSpec.Values) {
					continue
				}
				literal, ok := valueSpec.Values[index].(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					continue
				}
				value, err := strconv.Unquote(literal.Value)
				require.NoError(t, err)
				require.Truef(t, probed[value], "constant %s (%q) is not probed by go tool asm", name.Name, value)
			}
		}
	}
}

func hasSIMDPrefix(mnemonic string) bool {
	for _, prefix := range simdPrefixes {
		if strings.HasPrefix(mnemonic, prefix) {
			return true
		}
	}
	return false
}

func probeOperands(mnemonic string) string {
	switch {
	case mnemonic == V128Load:
		return " $0"
	case mnemonic == V128Store, mnemonic == V128Const, strings.Contains(mnemonic, "Lane"):
		return " $0, $1"
	default:
		return ""
	}
}

func assembleProbe(t *testing.T, goos string, goarch string, lines []string) {
	t.Helper()
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	rootOutput, err := exec.CommandContext(t.Context(), goBinary, "env", "GOROOT").Output()
	require.NoError(t, err)
	directory := t.TempDir()
	source := filepath.Join(directory, "probe.s")
	text := "#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n\t" + strings.Join(lines, "\n\t") + "\n\t" + Return + "\n"
	require.NoError(t, os.WriteFile(source, []byte(text), 0o600))
	include := filepath.Join(strings.TrimSpace(string(rootOutput)), "pkg", "include")
	command := exec.CommandContext(t.Context(), goBinary, "tool", "asm", "-p", "probe", "-I", include, "-o", filepath.Join(directory, "probe.o"), source)
	command.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)
	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "go tool asm rejected the probe:\n%s", output)
}
