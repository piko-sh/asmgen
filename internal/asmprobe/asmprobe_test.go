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

package asmprobe_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen/internal/asmprobe"
)

const (
	validSource           = "#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n\tRET\n"
	unknownMnemonicSource = "#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n\tNOTANINSTRUCTION\n\tRET\n"
)

func TestRunReportsTheAssemblerVerdict(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		goarch         string
		source         string
		expectedOutput string
		environment    []string
		expectError    bool
	}{
		{name: "valid ppc64le source", goarch: "ppc64le", source: validSource, environment: []string{"GOPPC64=power9"}},
		{name: "valid amd64 source", goarch: "amd64", source: validSource},
		{name: "unknown mnemonic", goarch: "ppc64", source: unknownMnemonicSource, expectError: true, expectedOutput: "unrecognized instruction"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			output, err := asmprobe.Run(t, testCase.goarch, testCase.environment, testCase.source)
			if testCase.expectError {
				require.Error(t, err)
				assert.Contains(t, output, testCase.expectedOutput)
				return
			}
			require.NoError(t, err, output)
		})
	}
}

func TestAssembleAcceptsValidSource(t *testing.T) {
	t.Parallel()

	asmprobe.Assemble(t, "ppc64", nil, validSource)
}
