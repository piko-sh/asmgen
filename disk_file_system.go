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
	"path/filepath"
	"strings"
	"sync"

	"piko.sh/safedisk"
)

const (
	// generatedFilePermission is the file mode of every generated source file.
	generatedFilePermission = 0o644

	// directoryPermission is the file mode used when creating parent directories.
	directoryPermission = 0o755

	// defaultMaximumReadBytes is the default cap on the size of an on-disk file read during
	// validation.
	defaultMaximumReadBytes int64 = 64 << 20
)

// DiskFileSystem implements FileSystemWriterPort and FileSystemReaderPort on the local
// filesystem, confined to a project root by a safedisk sandbox.
type DiskFileSystem struct {
	// sandbox confines every read and write to the project root.
	sandbox safedisk.Sandbox

	// closeErr stores the result of closing sandbox so repeat Close calls are idempotent.
	closeErr error

	// maximumReadBytes caps the size of a file read back for validation.
	maximumReadBytes int64

	// closeOnce ensures sandbox.Close runs exactly once.
	closeOnce sync.Once
}

// DiskOption configures a DiskFileSystem.
type DiskOption func(*diskConfig)

// diskConfig holds the resolved DiskFileSystem options.
type diskConfig struct {
	// maximumReadBytes caps the size of a file read back for validation.
	maximumReadBytes int64
}

var (
	_ FileSystemWriterPort = (*DiskFileSystem)(nil)

	_ FileSystemReaderPort = (*DiskFileSystem)(nil)
)

// NewDiskFileSystem opens a read-write sandbox rooted at root, creating the directory if
// it does not exist.
//
// Takes root (string) which is the project root every generated path is relative to.
// Takes options (...DiskOption) which configure the file system.
//
// Returns *DiskFileSystem which must be closed when no longer needed.
// Returns error when an option is invalid or the sandbox cannot be opened.
func NewDiskFileSystem(root string, options ...DiskOption) (*DiskFileSystem, error) {
	return newDiskFileSystemWithMode(root, safedisk.ModeReadWrite, options)
}

// NewReadOnlyDiskFileSystem opens an existing directory for read-only validation.
//
// Takes root (string) which is the existing project root directory.
// Takes options (...DiskOption) which configure the file system.
//
// Returns *DiskFileSystem which must be closed when no longer needed.
// Returns error when an option is invalid or the sandbox cannot be opened.
func NewReadOnlyDiskFileSystem(root string, options ...DiskOption) (*DiskFileSystem, error) {
	return newDiskFileSystemWithMode(root, safedisk.ModeReadOnly, options)
}

// NewDiskFileSystemFromSandbox takes ownership of a confined sandbox on success.
//
// The caller retains ownership on error.
//
// Takes sandbox (safedisk.Sandbox) which must confine reads and writes.
// Takes options (...DiskOption) which configure the file system.
//
// Returns *DiskFileSystem which must be closed when no longer needed.
// Returns error when the sandbox is nil, unconfined, or an option is invalid.
func NewDiskFileSystemFromSandbox(sandbox safedisk.Sandbox, options ...DiskOption) (*DiskFileSystem, error) {
	if sandbox == nil {
		return nil, fmt.Errorf("%w: sandbox is nil", ErrInvalidOption)
	}
	if sandbox.IsNoOp() {
		return nil, fmt.Errorf("%w: sandbox must confine paths and cannot be no-op", ErrInvalidOption)
	}
	config, err := newDiskConfig(options)
	if err != nil {
		return nil, err
	}
	return &DiskFileSystem{
		sandbox:          sandbox,
		closeErr:         nil,
		maximumReadBytes: config.maximumReadBytes,
		closeOnce:        sync.Once{},
	}, nil
}

// WriteFile writes data to path atomically, creating parent directories as needed.
//
// Takes path (string) which is the output path, relative to the project root.
// Takes data ([]byte) which is the file content.
//
// Returns error which wraps ErrCancelled and the context's cause if already cancelled, or
// reports an invalid path, directory creation failure or write failure.
func (d *DiskFileSystem) WriteFile(ctx context.Context, path string, data []byte) error {
	if ctx.Err() != nil {
		return cancelledError(ctx)
	}
	if err := validateRelativePath(path); err != nil {
		return err
	}
	cleaned := filepath.Clean(path)
	directory := filepath.Dir(cleaned)
	if err := d.sandbox.MkdirAll(directory, directoryPermission); err != nil {
		return fmt.Errorf("creating directory %q: %w", directory, err)
	}
	if err := d.sandbox.WriteFileAtomic(cleaned, data, generatedFilePermission); err != nil {
		return fmt.Errorf("writing %q: %w", cleaned, err)
	}
	return nil
}

// ReadFile reads a regular file within the configured size limit.
//
// A named pipe can still block the open if it replaces the file after the type check. The
// size check cannot detect edits that preserve the length.
//
// Takes path (string) which is the file path, relative to the project root.
//
// Returns []byte which holds the file contents on success.
// Returns error which wraps ErrCancelled and the context's cause if already cancelled.
// The error wraps ErrInvalidPath for invalid paths or non-regular files and
// fs.ErrNotExist for missing files. It wraps ErrExistingFileTooLarge for oversized files
// and ErrExistingFileChanged for a size mismatch during the read.
func (d *DiskFileSystem) ReadFile(ctx context.Context, path string) ([]byte, error) {
	if ctx.Err() != nil {
		return nil, cancelledError(ctx)
	}
	if err := validateRelativePath(path); err != nil {
		return nil, err
	}
	cleaned := filepath.Clean(path)
	info, err := d.sandbox.Stat(cleaned)
	if err != nil {
		return nil, fmt.Errorf("reading %q: %w", cleaned, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %q is not a regular file", ErrInvalidPath, cleaned)
	}
	data, size, err := d.sandbox.ReadFileLimit(cleaned, d.maximumReadBytes)
	if errors.Is(err, safedisk.ErrFileExceedsLimit) {
		if size <= d.maximumReadBytes {
			return nil, fmt.Errorf("%w: %q grew past the %d byte read limit while being read",
				ErrExistingFileChanged, cleaned, d.maximumReadBytes)
		}
		return nil, fmt.Errorf("%w: %q is %d bytes, limit %d", ErrExistingFileTooLarge, cleaned, size, d.maximumReadBytes)
	}
	if err != nil {
		return nil, fmt.Errorf("reading %q: %w", cleaned, err)
	}
	if int64(len(data)) != size {
		return nil, fmt.Errorf("%w: %q read %d of %d bytes", ErrExistingFileChanged, cleaned, len(data), size)
	}
	return data, nil
}

// Close releases the sandbox once and returns the stored close error on every call.
//
// Returns error when the sandbox fails to close.
func (d *DiskFileSystem) Close() error {
	d.closeOnce.Do(func() {
		if closeErr := d.sandbox.Close(); closeErr != nil {
			d.closeErr = fmt.Errorf("closing project root: %w", closeErr)
		}
	})
	return d.closeErr
}

// WithMaximumReadBytes sets the validation read limit, which defaults to 64 MiB.
//
// Takes maximumBytes (int64) which is the positive size cap in bytes.
//
// Returns DiskOption which applies the cap.
func WithMaximumReadBytes(maximumBytes int64) DiskOption {
	return func(config *diskConfig) { config.maximumReadBytes = maximumBytes }
}

// newDiskFileSystemWithMode opens a sandbox in the requested mode after validating
// options.
//
// Takes root (string) which is the project root directory.
// Takes mode (safedisk.Mode) which selects read-write or read-only access.
// Takes options ([]DiskOption) which configure the file system.
//
// Returns *DiskFileSystem which is ready for use and must be closed when no longer
// needed.
// Returns error when options are invalid or opening the sandbox fails.
func newDiskFileSystemWithMode(root string, mode safedisk.Mode, options []DiskOption) (*DiskFileSystem, error) {
	config, err := newDiskConfig(options)
	if err != nil {
		return nil, err
	}
	sandbox, err := safedisk.NewSandbox(root, mode)
	if err != nil {
		return nil, fmt.Errorf("opening project root %q: %w", root, err)
	}
	return &DiskFileSystem{
		sandbox:          sandbox,
		closeErr:         nil,
		maximumReadBytes: config.maximumReadBytes,
		closeOnce:        sync.Once{},
	}, nil
}

// newDiskConfig resolves DiskFileSystem options over the defaults.
//
// Takes options ([]DiskOption) which are applied in order.
//
// Returns diskConfig which holds the resolved options.
// Returns error when any option is nil or produces an invalid value.
func newDiskConfig(options []DiskOption) (diskConfig, error) {
	config := diskConfig{maximumReadBytes: defaultMaximumReadBytes}
	for index, option := range options {
		if option == nil {
			return diskConfig{}, fmt.Errorf("%w: disk option %d is nil", ErrInvalidOption, index)
		}
		option(&config)
	}
	if config.maximumReadBytes <= 0 {
		return diskConfig{}, fmt.Errorf("%w: maximum read bytes must be positive, got %d", ErrInvalidOption, config.maximumReadBytes)
	}
	return config, nil
}

// validateRelativePath checks that path is a non-empty local file path inside the project
// root and not a bare directory reference such as "." or "sub/".
//
// Takes path (string) which is the path to check.
//
// Returns error which wraps ErrInvalidPath when the path is empty, absolute, refers to a
// directory or escapes the root.
func validateRelativePath(path string) error {
	if path == "" || !filepath.IsLocal(path) || strings.HasSuffix(path, "/") || strings.HasSuffix(path, `\`) {
		return fmt.Errorf("%w: %q must be a relative file path inside the project root", ErrInvalidPath, path)
	}
	if filepath.Clean(path) == "." {
		return fmt.Errorf("%w: %q must name a file inside the project root", ErrInvalidPath, path)
	}
	return nil
}
