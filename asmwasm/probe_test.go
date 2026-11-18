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

func TestSIMDMnemonicsAssemble(t *testing.T) {
	t.Parallel()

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
	assembleProbe(t, "js", "wasm", lines)
}

func TestScalarMnemonicsAssemble(t *testing.T) {
	t.Parallel()

	lines := []string{
		"I32Const $1", I32Extend8S, I32Extend16S, "Drop",
		"I64Const $1", I64Extend8S, I64Extend16S, I64Extend32S, "Drop",
		"I32Const $0", I64Load16S + " $0", "Drop",
		"I32Const $0", I64Load16U + " $0", "Drop",
		"I32Const $0", "I64Const $1", I64Store16 + " $0",
		"I32Const $1", "I32Const $1", I32Rotl, "I32Const $1", I32Rotr, "Drop",
		"I64Const $1", "I64Const $1", I64Rotl, "I64Const $1", I64Rotr, "Drop",
		"F32Const $(1.5)", I32ReinterpretF32, F32ReinterpretI32, F32Ceil, F32Floor, F32Trunc, F32Nearest,
		"F32Const $(-1.0)", F32Copysign, "Drop",
		"F64Const $(1.5)", I64ReinterpretF64, F64ReinterpretI64, F64Ceil, F64Floor, F64Trunc, F64Nearest,
		"F64Const $(-1.0)", F64Copysign, "Drop",
		"I64Const $1", F64ConvertI64U, "Drop",
		"I32Const $1", F64ConvertI32S, "Drop",
		"I32Const $1", F64ConvertI32U, "Drop",
		"I32Const $1", F32ConvertI32S, "Drop",
		"I32Const $1", F32ConvertI32U, "Drop",
		"I64Const $1", F32ConvertI64S, "Drop",
		"I64Const $1", F32ConvertI64U, "Drop",
		"F64Const $(1.0)", I64TruncSatF64U, "Drop",
		"F32Const $(1.0)", I64TruncSatF32S, "Drop",
		"F32Const $(1.0)", I64TruncSatF32U, "Drop",
		"F64Const $(1.0)", I32TruncSatF64S, "Drop",
		"F64Const $(1.0)", I32TruncSatF64U, "Drop",
		"F32Const $(1.0)", I32TruncSatF32S, "Drop",
		"F32Const $(1.0)", I32TruncSatF32U, "Drop",
	}
	assembleProbe(t, "js", "wasm", lines)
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
	rootOutput, err := exec.Command(goBinary, "env", "GOROOT").Output()
	require.NoError(t, err)
	directory := t.TempDir()
	source := filepath.Join(directory, "probe.s")
	text := "#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n\t" + strings.Join(lines, "\n\t") + "\n\tRET\n"
	require.NoError(t, os.WriteFile(source, []byte(text), 0o600))
	include := filepath.Join(strings.TrimSpace(string(rootOutput)), "pkg", "include")
	command := exec.Command(goBinary, "tool", "asm", "-p", "probe", "-I", include, "-o", filepath.Join(directory, "probe.o"), source)
	command.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch)
	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "go tool asm rejected the probe:\n%s", output)
}
