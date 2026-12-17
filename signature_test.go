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

package asmgen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSignatureLaysOutTheABI0Frame(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		operands  map[string]string
		name      string
		frame     string
		arguments []Parameter
		results   []Parameter
	}{
		{
			name:      "two slices to a float64",
			arguments: []Parameter{{Name: "a", Kind: ParameterSlice}, {Name: "b", Kind: ParameterSlice}},
			results:   []Parameter{{Name: "ret", Kind: ParameterFloat64}},
			frame:     "$0-56",
			operands: map[string]string{
				"a_base": "a_base+0(FP)", "a_len": "a_len+8(FP)", "a_cap": "a_cap+16(FP)",
				"b_base": "b_base+24(FP)", "ret": "ret+48(FP)",
			},
		},
		{
			name:      "slice and byte to int, results start word aligned",
			arguments: []Parameter{{Name: "b", Kind: ParameterSlice}, {Name: "c", Kind: ParameterByte}},
			results:   []Parameter{{Name: "ret", Kind: ParameterWord}},
			frame:     "$0-40",
			operands:  map[string]string{"c": "c+24(FP)", "ret": "ret+32(FP)"},
		},
		{
			name:      "bool result is not padded",
			arguments: []Parameter{{Name: "a", Kind: ParameterString}, {Name: "b", Kind: ParameterString}},
			results:   []Parameter{{Name: "ret", Kind: ParameterByte}},
			frame:     "$0-33",
			operands:  map[string]string{"b_len": "b_len+24(FP)", "ret": "ret+32(FP)"},
		},
		{
			name:      "trailing float32 without results is not padded",
			arguments: []Parameter{{Name: "dst", Kind: ParameterSlice}, {Name: "a", Kind: ParameterSlice}, {Name: "k", Kind: ParameterFloat32}},
			results:   nil,
			frame:     "$0-52",
			operands:  map[string]string{"k": "k+48(FP)"},
		},
		{
			name: "small scalars align naturally",
			arguments: []Parameter{
				{Name: "flag", Kind: ParameterByte}, {Name: "count", Kind: ParameterWord32},
				{Name: "signed32", Kind: ParameterInt32}, {Name: "scale", Kind: ParameterFloat32},
				{Name: "value", Kind: ParameterFloat64},
			},
			results:  nil,
			frame:    "$0-24",
			operands: map[string]string{"flag": "flag+0(FP)", "count": "count+4(FP)", "signed32": "signed32+8(FP)", "scale": "scale+12(FP)", "value": "value+16(FP)"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			signature, err := NewSignature(testCase.arguments, testCase.results)
			require.NoError(t, err)
			frame, err := signature.FrameSize(0)
			require.NoError(t, err)
			assert.Equal(t, testCase.frame, frame)
			for name, operand := range testCase.operands {
				slot, err := signature.Slot(name)
				require.NoError(t, err)
				assert.Equal(t, operand, slot.Operand(), name)
			}
		})
	}
}

func TestSignatureReportsUnknownSlotsAndCopiesItsLayout(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		slot string
	}{
		{name: "missing slot", slot: "c_base"},
		{name: "slice parent name is not a slot", slot: "a"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			signature, err := NewSignature([]Parameter{{Name: "a", Kind: ParameterSlice}}, nil)
			require.NoError(t, err)
			_, err = signature.Slot(testCase.slot)
			require.ErrorIs(t, err, ErrUnknownSlot)
			require.ErrorContains(t, err, testCase.slot)

			slots := signature.Slots()
			slots[0].Name = "changed"
			first, err := signature.Slot("a_base")
			require.NoError(t, err)
			assert.Equal(t, 0, first.Offset)
			assert.Equal(t, 24, signature.ArgumentSize())
			frame, err := signature.FrameSize(16)
			require.NoError(t, err)
			assert.Equal(t, "$16-24", frame)
		})
	}
}

func TestNewSignatureRejectsInvalidParameters(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		arguments []Parameter
		results   []Parameter
	}{
		{name: "empty argument name", arguments: []Parameter{{Name: "", Kind: ParameterWord}}, results: nil},
		{name: "argument name with punctuation", arguments: []Parameter{{Name: "a+0(FP)", Kind: ParameterWord}}, results: nil},
		{name: "argument name starting with digit", arguments: []Parameter{{Name: "1arg", Kind: ParameterWord}}, results: nil},
		{name: "empty result name", arguments: nil, results: []Parameter{{Name: "", Kind: ParameterWord}}},
		{name: "unknown kind", arguments: []Parameter{{Name: "a", Kind: ParameterKind(99)}}, results: nil},
		{name: "duplicate name", arguments: []Parameter{{Name: "a", Kind: ParameterWord}, {Name: "a", Kind: ParameterByte}}, results: nil},
		{
			name:      "derived slot collides with a scalar",
			arguments: []Parameter{{Name: "a", Kind: ParameterSlice}, {Name: "a_len", Kind: ParameterWord}},
			results:   nil,
		},
		{name: "result collides with argument", arguments: []Parameter{{Name: "ret", Kind: ParameterWord}}, results: []Parameter{{Name: "ret", Kind: ParameterWord}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewSignature(testCase.arguments, testCase.results)
			require.ErrorIs(t, err, ErrInvalidParameter)
		})
	}
}

func TestSignatureFrameSizeRejectsNegativeLocals(t *testing.T) {
	t.Parallel()

	signature, err := NewSignature(nil, nil)
	require.NoError(t, err)
	_, err = signature.FrameSize(-8)
	require.ErrorIs(t, err, ErrInvalidFrame)
}

func TestScalarSizeRejectsCompositeKinds(t *testing.T) {
	t.Parallel()

	for _, kind := range []ParameterKind{ParameterSlice, ParameterString, ParameterKind(-1)} {
		_, ok := scalarSize(kind)
		assert.False(t, ok, "kind %d", kind)
	}
}

func TestSignatureFramesPassGoVet(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("runs go vet on a generated package")
	}
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	functions := []struct {
		name      string
		arguments []Parameter
		results   []Parameter
	}{
		{name: "scaleNoResult", arguments: []Parameter{{Name: "dst", Kind: ParameterSlice}, {Name: "k", Kind: ParameterFloat32}}},
		{name: "narrowOnly", arguments: []Parameter{{Name: "x", Kind: ParameterWord32}}},
		{
			name: "everyScalar",
			arguments: []Parameter{
				{Name: "b", Kind: ParameterByte}, {Name: "i8", Kind: ParameterInt8}, {Name: "w16", Kind: ParameterWord16},
				{Name: "i16", Kind: ParameterInt16}, {Name: "w32", Kind: ParameterWord32}, {Name: "i32", Kind: ParameterInt32},
				{Name: "f32", Kind: ParameterFloat32}, {Name: "f64", Kind: ParameterFloat64}, {Name: "w", Kind: ParameterWord},
			},
			results: []Parameter{{Name: "ret", Kind: ParameterWord}},
		},
		{
			name:      "stringToPair",
			arguments: []Parameter{{Name: "s", Kind: ParameterString}, {Name: "d", Kind: ParameterFloat64}},
			results:   []Parameter{{Name: "r1", Kind: ParameterFloat32}, {Name: "r2", Kind: ParameterByte}},
		},
		{name: "resultOnly", results: []Parameter{{Name: "ret", Kind: ParameterWord}}},
		{name: "narrowResult", arguments: []Parameter{{Name: "a", Kind: ParameterInt8}}, results: []Parameter{{Name: "ret", Kind: ParameterInt16}}},
	}
	moves := map[string]map[ParameterKind]string{
		"amd64": {
			ParameterWord: "MOVQ", ParameterWord32: "MOVL", ParameterInt32: "MOVL", ParameterByte: "MOVB", ParameterInt8: "MOVB",
			ParameterWord16: "MOVW", ParameterInt16: "MOVW", ParameterFloat64: "MOVSD", ParameterFloat32: "MOVSS",
		},
		"arm64": {
			ParameterWord: "MOVD", ParameterWord32: "MOVW", ParameterInt32: "MOVW", ParameterByte: "MOVB", ParameterInt8: "MOVB",
			ParameterWord16: "MOVH", ParameterInt16: "MOVH", ParameterFloat64: "FMOVD", ParameterFloat32: "FMOVS",
		},
		"ppc64le": {
			ParameterWord: "MOVD", ParameterWord32: "MOVWZ", ParameterInt32: "MOVW", ParameterByte: "MOVBZ", ParameterInt8: "MOVB",
			ParameterWord16: "MOVHZ", ParameterInt16: "MOVH", ParameterFloat64: "FMOVD", ParameterFloat32: "FMOVS",
		},
		"ppc64": {
			ParameterWord: "MOVD", ParameterWord32: "MOVWZ", ParameterInt32: "MOVW", ParameterByte: "MOVBZ", ParameterInt8: "MOVB",
			ParameterWord16: "MOVHZ", ParameterInt16: "MOVH", ParameterFloat64: "FMOVD", ParameterFloat32: "FMOVS",
		},
		"s390x": {
			ParameterWord: "MOVD", ParameterWord32: "MOVWZ", ParameterInt32: "MOVW", ParameterByte: "MOVBZ", ParameterInt8: "MOVB",
			ParameterWord16: "MOVHZ", ParameterInt16: "MOVH", ParameterFloat64: "FMOVD", ParameterFloat32: "FMOVS",
		},
		"wasm": {
			ParameterWord: "MOVD", ParameterWord32: "MOVW", ParameterInt32: "MOVW", ParameterByte: "MOVB", ParameterInt8: "MOVB",
			ParameterWord16: "MOVH", ParameterInt16: "MOVH", ParameterFloat64: "MOVD", ParameterFloat32: "MOVW",
		},
	}
	registers := map[string][2]string{
		"amd64":   {"AX", "X0"},
		"arm64":   {"R0", "F0"},
		"ppc64le": {"R3", "F0"},
		"ppc64":   {"R3", "F0"},
		"s390x":   {"R2", "F0"},
		"wasm":    {"R0", "R0"},
	}
	goTypes := map[ParameterKind]string{
		ParameterWord: "int64", ParameterWord32: "uint32", ParameterInt32: "int32", ParameterByte: "byte", ParameterInt8: "int8",
		ParameterWord16: "uint16", ParameterInt16: "int16", ParameterFloat64: "float64", ParameterFloat32: "float32",
		ParameterSlice: "[]float32", ParameterString: "string",
	}

	directory := t.TempDir()
	declarations := []string{"package probe\n"}
	assembly := map[string][]string{
		"amd64":   {"#include \"textflag.h\"\n"},
		"arm64":   {"#include \"textflag.h\"\n"},
		"ppc64le": {"#include \"textflag.h\"\n"},
		"ppc64":   {"#include \"textflag.h\"\n"},
		"s390x":   {"#include \"textflag.h\"\n"},
		"wasm":    {"#include \"textflag.h\"\n"},
	}
	for _, function := range functions {
		signature, err := NewSignature(function.arguments, function.results)
		require.NoError(t, err)
		frame, err := signature.FrameSize(0)
		require.NoError(t, err)
		declarations = append(declarations, "func "+function.name+"("+goParameters(function.arguments, goTypes)+") ("+
			goParameters(function.results, goTypes)+")\n")
		resultNames := make(map[string]bool)
		for _, result := range function.results {
			resultNames[result.Name] = true
		}
		for architecture, table := range moves {
			lines := []string{"TEXT \u00b7" + function.name + "(SB), NOSPLIT, " + frame}
			for _, slot := range signature.Slots() {
				register := registers[architecture][0]
				if slot.Kind == ParameterFloat64 || slot.Kind == ParameterFloat32 {
					register = registers[architecture][1]
				}
				if resultNames[slot.Name] {
					lines = append(lines, "\t"+table[slot.Kind]+" "+register+", "+slot.Operand())
					continue
				}
				lines = append(lines, "\t"+table[slot.Kind]+" "+slot.Operand()+", "+register)
			}
			assembly[architecture] = append(assembly[architecture], strings.Join(append(lines, "\tRET"), "\n")+"\n")
		}
	}
	require.NoError(t, os.WriteFile(filepath.Join(directory, "go.mod"), []byte("module probe\n\ngo 1.27.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(directory, "probe.go"), []byte(strings.Join(declarations, "\n")), 0o600))
	for architecture, lines := range assembly {
		path := filepath.Join(directory, "probe_"+architecture+".s")
		require.NoError(t, os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o600))
	}
	for architecture, lines := range assembly {
		goos := "linux"
		if architecture == "wasm" {
			goos = "js"
		}
		vet := exec.CommandContext(t.Context(), goBinary, "vet", "./...")
		vet.Dir = directory
		vet.Env = append(os.Environ(), "GOWORK=off", "GOOS="+goos, "GOARCH="+architecture)
		output, err := vet.CombinedOutput()
		require.NoErrorf(t, err, "go vet rejected the %s frames:\n%s\n%s", architecture, output, strings.Join(lines, "\n"))
	}
}

func goParameters(parameters []Parameter, goTypes map[ParameterKind]string) string {
	parts := make([]string, 0, len(parameters))
	for _, parameter := range parameters {
		parts = append(parts, parameter.Name+" "+goTypes[parameter.Kind])
	}
	return strings.Join(parts, ", ")
}
