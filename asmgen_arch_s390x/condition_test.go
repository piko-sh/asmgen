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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_s390x"
)

func TestEveryConditionSpellingAssembles(t *testing.T) {
	t.Parallel()

	conditions := []asmgen_arch_s390x.Condition{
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

	architecture := asmgen_arch_s390x.New()
	emitter := asmgen.NewEmitter()
	emitter.Line("TEXT \xc2\xb7conditions(SB), $0-0")
	for _, condition := range conditions {
		architecture.BranchIf(emitter, condition, "done")
	}
	architecture.BranchMask(emitter, 7, "done")
	emitter.Label("done")
	architecture.Return(emitter)
	require.NoError(t, emitter.Err())

	goBinary, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found in PATH")
	}
	gorootOutput, err := exec.CommandContext(t.Context(), goBinary, "env", "GOROOT").Output()
	require.NoError(t, err)
	goroot := strings.TrimSpace(string(gorootOutput))

	directory := t.TempDir()
	sourcePath := filepath.Join(directory, "probe.s")
	objectPath := filepath.Join(directory, "probe.o")
	require.NoError(t, os.WriteFile(sourcePath, emitter.Bytes(), 0o600))

	command := exec.CommandContext(t.Context(), goBinary, "tool", "asm",
		"-I", filepath.Join(goroot, "pkg", "include"),
		"-o", objectPath, sourcePath)
	command.Env = append(os.Environ(), "GOOS=linux", "GOARCH=s390x")
	output, err := command.CombinedOutput()
	require.NoErrorf(t, err, "go tool asm (s390x) rejected:\n%s\n%s", emitter.String(), output)
}
