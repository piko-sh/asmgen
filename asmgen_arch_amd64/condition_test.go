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
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEveryConditionSpellingAssembles(t *testing.T) {
	t.Parallel()

	conditions := slices.Sorted(maps.Keys(conditionSpellings))
	lines := []string{"done:"}
	for _, condition := range conditions {
		require.True(t, condition.Valid())
		lines = append(lines, "\tJ"+string(condition)+" done")
	}
	lines = append(lines, "\tRET")
	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	rootOutput, err := exec.Command(goBinary, "env", "GOROOT").Output()
	require.NoError(t, err)
	directory := t.TempDir()
	source := filepath.Join(directory, "conditions.s")
	text := "#include \"textflag.h\"\nTEXT ·conditions(SB), NOSPLIT, $0-0\n" + strings.Join(lines, "\n") + "\n"
	require.NoError(t, os.WriteFile(source, []byte(text), 0o600))
	include := filepath.Join(strings.TrimSpace(string(rootOutput)), "pkg", "include")
	command := exec.Command(goBinary, "tool", "asm", "-p", "probe", "-I", include, "-o", filepath.Join(directory, "conditions.o"), source)
	command.Env = append(os.Environ(), "GOOS=linux", "GOARCH=amd64")
	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "go tool asm rejected a condition:\n%s", output)
}
