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
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/safedisk"
)

type shortReadSandbox struct {
	*safedisk.MockSandbox
}

func (s *shortReadSandbox) ReadFileLimit(string, int64) ([]byte, int64, error) {
	return []byte("ab"), 4, nil
}

type grownReadSandbox struct {
	*safedisk.MockSandbox
}

func (s *grownReadSandbox) ReadFileLimit(name string, maximumBytes int64) ([]byte, int64, error) {
	return nil, 2, fmt.Errorf("%w: %q grew past %d bytes during read", safedisk.ErrFileExceedsLimit, name, maximumBytes)
}

func newMockSandbox(t *testing.T, files ...string) *safedisk.MockSandbox {
	t.Helper()
	sandbox := safedisk.NewMockSandbox("/root", safedisk.ModeReadWrite)
	for _, name := range files {
		sandbox.AddFile(name, []byte("data"))
	}
	t.Cleanup(func() {
		if closeErr := sandbox.Close(); closeErr != nil {
			t.Logf("closing mock sandbox: %v", closeErr)
		}
	})
	return sandbox
}

func newMockFileSystem(t *testing.T, sandbox safedisk.Sandbox, options ...DiskOption) *DiskFileSystem {
	t.Helper()
	fileSystem, err := NewDiskFileSystemFromSandbox(sandbox, options...)
	require.NoError(t, err)
	t.Cleanup(func() {
		if closeErr := fileSystem.Close(); closeErr != nil {
			t.Logf("closing mock file system: %v", closeErr)
		}
	})
	return fileSystem
}

func TestDiskFileSystemRoundTrip(t *testing.T) {
	t.Parallel()

	fileSystem, root := newDiskFileSystem(t)
	target := filepath.Join("sub", "out.s")
	content := []byte("line1\nline2\n")

	require.NoError(t, fileSystem.WriteFile(t.Context(), target, content))
	require.NoError(t, fileSystem.WriteFile(t.Context(), target, []byte("replaced\n")))
	require.NoError(t, fileSystem.WriteFile(t.Context(), target, content))

	info, err := os.Stat(filepath.Join(root, target))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(generatedFilePermission), info.Mode().Perm())

	data, err := fileSystem.ReadFile(t.Context(), target)
	require.NoError(t, err)
	assert.Equal(t, content, data)

	entries, err := os.ReadDir(filepath.Join(root, "sub"))
	require.NoError(t, err)
	require.Len(t, entries, 1, "atomic writes must not leave temporary files")
	assert.Equal(t, "out.s", entries[0].Name())

	_, err = fileSystem.ReadFile(t.Context(), "missing.s")
	assert.True(t, errors.Is(err, fs.ErrNotExist), "missing files must wrap fs.ErrNotExist, got %v", err)
}

func TestDiskFileSystemRejectsPathsOutsideTheRoot(t *testing.T) {
	t.Parallel()

	fileSystem, root := newDiskFileSystem(t)
	for _, path := range []string{"", ".", "sub/", "../escape.s", "/tmp/absolute.s", filepath.Join("a", "..", "..", "b.s")} {
		require.ErrorIs(t, fileSystem.WriteFile(t.Context(), path, []byte("x")), ErrInvalidPath, path)
		_, err := fileSystem.ReadFile(t.Context(), path)
		require.ErrorIs(t, err, ErrInvalidPath, path)
	}
	_, err := os.Stat(filepath.Join(filepath.Dir(root), "escape.s"))
	assert.True(t, errors.Is(err, fs.ErrNotExist))
}

func TestDiskFileSystemEnforcesTheReadLimit(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	fileSystem, err := NewDiskFileSystem(root, WithMaximumReadBytes(4))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, fileSystem.Close()) })

	require.NoError(t, fileSystem.WriteFile(t.Context(), "big.s", []byte(strings.Repeat("x", 5))))
	_, err = fileSystem.ReadFile(t.Context(), "big.s")
	require.ErrorIs(t, err, ErrExistingFileTooLarge)

	short := newMockFileSystem(t, &shortReadSandbox{MockSandbox: newMockSandbox(t, "cut.s")})
	_, err = short.ReadFile(t.Context(), "cut.s")
	require.ErrorIs(t, err, ErrExistingFileChanged, "a read shorter than the reported size must not pass silently")
	assert.NotErrorIs(t, err, ErrExistingFileTooLarge)

	grown := newMockFileSystem(t, &grownReadSandbox{MockSandbox: newMockSandbox(t, "grew.s")}, WithMaximumReadBytes(4))
	_, err = grown.ReadFile(t.Context(), "grew.s")
	require.ErrorIs(t, err, ErrExistingFileChanged, "a file that grew past the limit while being read must not pass silently")
	assert.NotErrorIs(t, err, ErrExistingFileTooLarge)
	assert.NotContains(t, err.Error(), "is 2 bytes")
}

func TestDiskFileSystemRejectsNonRegularFiles(t *testing.T) {
	t.Parallel()

	fileSystem, root := newDiskFileSystem(t)
	require.NoError(t, os.Mkdir(filepath.Join(root, "directory.s"), 0o750))

	_, err := fileSystem.ReadFile(t.Context(), "directory.s")
	require.ErrorIs(t, err, ErrInvalidPath)
}

func TestDiskFileSystemStopsWhenTheContextEnds(t *testing.T) {
	t.Parallel()

	fileSystem, root := newDiskFileSystem(t)
	ctx, cancel := context.WithCancelCause(t.Context())
	cause := errors.New("stopped")
	cancel(cause)

	err := fileSystem.WriteFile(ctx, "out.s", []byte("x"))
	require.ErrorIs(t, err, ErrCancelled)
	require.ErrorIs(t, err, cause)
	_, statErr := os.Stat(filepath.Join(root, "out.s"))
	assert.ErrorIs(t, statErr, fs.ErrNotExist)

	_, err = fileSystem.ReadFile(ctx, "out.s")
	require.ErrorIs(t, err, ErrCancelled)
	require.ErrorIs(t, err, cause)
}

func TestDiskFileSystemOptionsAndConstruction(t *testing.T) {
	t.Parallel()

	_, err := NewDiskFileSystem(t.TempDir(), WithMaximumReadBytes(0))
	require.ErrorIs(t, err, ErrInvalidOption)

	_, err = NewDiskFileSystemFromSandbox(nil)
	require.ErrorIs(t, err, ErrInvalidOption)

	_, err = NewDiskFileSystemFromSandbox(newMockSandbox(t), WithMaximumReadBytes(-1))
	require.ErrorIs(t, err, ErrInvalidOption)

	_, err = NewDiskFileSystem(t.TempDir(), nil)
	require.ErrorIs(t, err, ErrInvalidOption)

	noOpSandbox, err := safedisk.NewNoOpSandbox(t.TempDir(), safedisk.ModeReadWrite)
	require.NoError(t, err)
	t.Cleanup(func() { _ = noOpSandbox.Close() })
	_, err = NewDiskFileSystemFromSandbox(noOpSandbox)
	require.ErrorIs(t, err, ErrInvalidOption)

	readOnlyRoot := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(readOnlyRoot, "existing.s"), []byte("ok\n"), 0o600))
	readOnly, err := NewReadOnlyDiskFileSystem(readOnlyRoot)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, readOnly.Close()) })
	data, err := readOnly.ReadFile(t.Context(), "existing.s")
	require.NoError(t, err)
	assert.Equal(t, "ok\n", string(data))
	require.Error(t, readOnly.WriteFile(t.Context(), "new.s", []byte("fail")))

	_, err = NewDiskFileSystem("")
	require.Error(t, err)

	blocker := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(blocker, []byte("x"), 0o600))
	_, err = NewDiskFileSystem(filepath.Join(blocker, "child"))
	require.Error(t, err, "a root beneath a regular file cannot be opened")
}

func TestDiskFileSystemPropagatesSandboxErrors(t *testing.T) {
	t.Parallel()

	sandboxError := errors.New("sandbox failure")
	testCases := []struct {
		configure func(sandbox *safedisk.MockSandbox)
		operation func(fileSystem *DiskFileSystem) error
		name      string
	}{
		{
			name:      "mkdir failure",
			configure: func(sandbox *safedisk.MockSandbox) { sandbox.MkdirAllErr = sandboxError },
			operation: func(fileSystem *DiskFileSystem) error { return fileSystem.WriteFile(t.Context(), "a/b.s", nil) },
		},
		{
			name:      "atomic write failure",
			configure: func(sandbox *safedisk.MockSandbox) { sandbox.WriteFileAtomicErr = sandboxError },
			operation: func(fileSystem *DiskFileSystem) error { return fileSystem.WriteFile(t.Context(), "b.s", nil) },
		},
		{
			name:      "stat failure",
			configure: func(sandbox *safedisk.MockSandbox) { sandbox.StatErr = sandboxError },
			operation: func(fileSystem *DiskFileSystem) error {
				_, err := fileSystem.ReadFile(t.Context(), "b.s")
				return err
			},
		},
		{
			name:      "read failure",
			configure: func(sandbox *safedisk.MockSandbox) { sandbox.ReadFileLimitErr = sandboxError },
			operation: func(fileSystem *DiskFileSystem) error {
				_, err := fileSystem.ReadFile(t.Context(), "b.s")
				return err
			},
		},
		{
			name:      "close failure",
			configure: func(sandbox *safedisk.MockSandbox) { sandbox.CloseErr = sandboxError },
			operation: func(fileSystem *DiskFileSystem) error { return fileSystem.Close() },
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			sandbox := newMockSandbox(t, "b.s")
			testCase.configure(sandbox)
			require.ErrorIs(t, testCase.operation(newMockFileSystem(t, sandbox)), sandboxError)
		})
	}
}

func TestDiskFileSystemCloseIsIdempotent(t *testing.T) {
	t.Parallel()

	sandbox := newMockSandbox(t)
	fileSystem := newMockFileSystem(t, sandbox)
	require.NoError(t, fileSystem.Close())
	require.NoError(t, fileSystem.Close())
	assert.Equal(t, 1, sandbox.CallCounts["Close"])

	failingSandbox := newMockSandbox(t)
	closeFailure := errors.New("close failed")
	failingSandbox.CloseErr = closeFailure
	failingFileSystem := newMockFileSystem(t, failingSandbox)
	require.ErrorIs(t, failingFileSystem.Close(), closeFailure)
	require.ErrorIs(t, failingFileSystem.Close(), closeFailure)
	assert.Equal(t, 1, failingSandbox.CallCounts["Close"])
}
