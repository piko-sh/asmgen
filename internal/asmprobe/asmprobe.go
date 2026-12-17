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

package asmprobe

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	// probeFileMode is the permission used for the probe source written to the test
	// temporary directory.
	probeFileMode = 0o600

	// goCommand is the go command, resolved through PATH.
	goCommand = "go"

	// includeDirectoryName links to the toolchain's assembler headers, such as textflag.h,
	// inside the probe directory.
	includeDirectoryName = "include"

	// sourceFileName is the probe source file inside the probe directory.
	sourceFileName = "probe.s"

	// objectFileName is the object file the assembler writes inside the probe directory.
	objectFileName = "probe.o"
)

// Assemble assembles source for goarch with go tool asm and fails t when the assembler
// rejects it.
//
// Takes t (testing.TB) which is the calling test, skipped when no go command exists.
// Takes goarch (string) which is the GOARCH to assemble for, such as "ppc64le".
// Takes environment ([]string) which holds extra environment entries, such as
// "GOPPC64=power9".
// Takes source (string) which is the assembly source text.
func Assemble(t testing.TB, goarch string, environment []string, source string) {
	t.Helper()
	output, err := Run(t, goarch, environment, source)
	require.NoErrorf(t, err, "go tool asm (%s %v) rejected:\n%s\n%s", goarch, environment, source, output)
}

// Run assembles source for goarch with go tool asm and returns the assembler's output.
//
// Takes t (testing.TB) which is the calling test, skipped when no go command exists.
// Takes goarch (string) which is the GOARCH to assemble for, such as "ppc64le".
// Takes environment ([]string) which holds extra environment entries, such as
// "GOPPC64=power9".
// Takes source (string) which is the assembly source text.
//
// Returns string which is the assembler's combined standard output and error.
// Returns error which is non-nil when the assembler rejects source.
func Run(t testing.TB, goarch string, environment []string, source string) (string, error) {
	t.Helper()
	if _, err := exec.LookPath(goCommand); err != nil {
		t.Skip("go command not found in PATH")
	}
	rootOutput, err := exec.CommandContext(t.Context(), goCommand, "env", "GOROOT").Output()
	require.NoError(t, err)
	directory := t.TempDir()
	include := filepath.Join(strings.TrimSpace(string(rootOutput)), "pkg", "include")
	require.NoError(t, os.Symlink(include, filepath.Join(directory, includeDirectoryName)))
	require.NoError(t, os.WriteFile(filepath.Join(directory, sourceFileName), []byte(source), probeFileMode))

	command := exec.CommandContext(t.Context(), goCommand, "tool", "asm",
		"-p", "probe", "-I", includeDirectoryName, "-o", objectFileName, sourceFileName)
	command.Dir = directory
	command.Env = append(append(os.Environ(), "GOOS=linux", "GOARCH="+goarch), environment...)
	output, err := command.CombinedOutput()
	return string(output), err
}
