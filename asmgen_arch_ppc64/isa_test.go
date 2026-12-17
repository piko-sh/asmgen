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

package asmgen_arch_ppc64

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"piko.sh/asmgen/asmppc64"
	"piko.sh/asmgen/internal/asmprobe"
)

func TestEveryGatedMnemonicIsAGoMnemonic(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		mnemonics map[string]struct{}
		name      string
	}{
		{name: "power9", mnemonics: power9Mnemonics},
		{name: "power10", mnemonics: power10Mnemonics},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var source strings.Builder
			source.WriteString("TEXT ·probe(SB), $0-0\n")
			for _, mnemonic := range slices.Sorted(maps.Keys(testCase.mnemonics)) {
				source.WriteString("\t" + mnemonic + "\n")
			}
			source.WriteString("\tRET\n")
			output, _ := asmprobe.Run(t, "ppc64le", []string{"GOPPC64=power10"}, source.String())
			assert.NotContains(t, output, "unrecognized instruction")
		})
	}
}

func TestRequiredISA(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		mnemonic string
		expected ISALevel
	}{
		{mnemonic: asmppc64.OperationMove64Bits, expected: ISAPower8},
		{mnemonic: asmppc64.OperationCompareEqualBytes, expected: ISAPower9},
		{mnemonic: asmppc64.OperationVectorScalarByteReverseDoubleword, expected: ISAPower9},
		{mnemonic: asmppc64.OperationByteReverse64Bits, expected: ISAPower10},
		{mnemonic: "XVF64GERPP", expected: ISAPower10},
		{mnemonic: "PLD", expected: ISAPower10},
	}
	for _, testCase := range testCases {
		t.Run(testCase.mnemonic, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expected, requiredISA(testCase.mnemonic))
		})
	}
}

func TestISALevelValidity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		level    ISALevel
		expected bool
	}{
		{name: "power8", level: ISAPower8, expected: true},
		{name: "power9", level: ISAPower9, expected: true},
		{name: "power10", level: ISAPower10, expected: true},
		{name: "beyond power10", level: ISAPower10 + 1, expected: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expected, testCase.level.Valid())
		})
	}
}
