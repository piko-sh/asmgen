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

// HandlerDefinition describes a single assembly TEXT block to generate for each target
// architecture. The type parameter A constrains which architecture port interface the
// handler's Emit function expects, allowing domain-specific handlers to require
// domain-specific adapter methods.
type HandlerDefinition[A ArchitecturePort] struct {
	// CommentFunction overrides Comment with text generated for each architecture.
	CommentFunction func(arch Architecture) string

	// Emit generates the handler body through the architecture adapter.
	//
	// Failures reported with emitter.Fail and recovered panics are wrapped in
	// ErrHandlerEmission.
	Emit func(emitter *Emitter, architecture A)

	// Name is the Go symbol name for the TEXT directive (e.g. "handlerAddInt").
	Name string

	// Comment is the text above the TEXT directive when CommentFunction is unset.
	//
	// An empty comment emits no comment line.
	Comment string

	// FrameSize is the TEXT frame size, such as "$0-8", unless ArchFrameSize overrides it.
	FrameSize string

	// Flags holds optional TEXT directive flags, overridden by ArchFlags for the active
	// architecture.
	Flags string

	// ArchFlags optionally overrides Flags per architecture.
	ArchFlags map[Architecture]string

	// ArchFrameSize optionally overrides FrameSize per architecture.
	ArchFrameSize map[Architecture]string

	// Architectures, when non-nil, restricts this handler to only the listed architectures.
	//
	// When nil, the handler is generated for all target architectures. A non-nil empty slice
	// is rejected with ErrEmptyArchitectures.
	Architectures []Architecture
}

// FileGroup collects handler definitions that belong to a single .s output file,
// producing one .s file per target architecture.
type FileGroup[A ArchitecturePort] struct {
	// BaseName is the output file name stem without the architecture suffix.
	BaseName string

	// OutputDir is the directory where generated files are written, relative to the project
	// root.
	OutputDir string

	// BuildConstraint is the build expression to which the generator appends the
	// architecture.
	//
	// An empty expression selects the architecture alone. OR expressions are parenthesised
	// before the architecture is appended. Invalid expressions are rejected with
	// ErrInvalidOption.
	BuildConstraint string

	// HeaderComment is optional text after the includes when HeaderCommentFunction is unset.
	HeaderComment string

	// HeaderCommentFunction overrides HeaderComment with text generated for each
	// architecture.
	HeaderCommentFunction func(arch Architecture) string

	// Includes lists .h files to #include at the top of the generated file.
	//
	// A "_<architecture>" suffix before the extension, such as "offsets_amd64.h", is
	// rewritten to the architecture being generated.
	Includes []string

	// ArchBuildConstraint optionally overrides BuildConstraint before the architecture
	// suffix is appended.
	ArchBuildConstraint map[Architecture]string

	// Handlers lists the handler definitions in output order.
	Handlers []HandlerDefinition[A]

	// Architectures, when non-nil, restricts the whole group to the listed architectures.
	//
	// When nil, the group produces one file per target architecture. A non-nil empty slice
	// is rejected with ErrEmptyArchitectures.
	Architectures []Architecture
}

// HeaderFile describes a .h header file to generate.
//
// Exactly one of Emit and EmitWithError must be set.
type HeaderFile struct {
	// Emit generates the header content for the target architectures.
	Emit func(archs []ArchitecturePort) string

	// EmitWithError generates content and returns errors that generation wraps in
	// ErrFileEmission.
	EmitWithError func(archs []ArchitecturePort) (string, error)

	// Name is the output file name (e.g. "dispatch_offsets.h").
	Name string

	// Dir is the output directory, relative to the project root.
	Dir string
}

// GoFile describes a Go source file to generate alongside assembly files.
//
// Exactly one of Emit and EmitWithError must be set.
type GoFile struct {
	// Emit generates the file content for the target architectures.
	Emit func(archs []ArchitecturePort) string

	// EmitWithError generates content and returns errors that generation wraps in
	// ErrFileEmission.
	EmitWithError func(archs []ArchitecturePort) (string, error)

	// Name is the output file name (e.g. "asm_call_trampolines_tier2_generated.go").
	Name string

	// Dir is the output directory, relative to the project root.
	Dir string
}

// Architecture identifies a target processor architecture for assembly generation.
type Architecture string

const (
	// ArchitectureAMD64 targets the x86-64 (amd64) architecture.
	ArchitectureAMD64 Architecture = "amd64"

	// ArchitectureARM64 targets the ARM 64-bit (arm64) architecture.
	ArchitectureARM64 Architecture = "arm64"

	// ArchitectureWASM targets WebAssembly (wasm) through the Go assembler's wasm syntax.
	ArchitectureWASM Architecture = "wasm"

	// ArchitecturePPC64LE targets 64-bit PowerPC little-endian (ppc64le).
	ArchitecturePPC64LE Architecture = "ppc64le"

	// ArchitecturePPC64 targets 64-bit PowerPC big-endian (ppc64).
	ArchitecturePPC64 Architecture = "ppc64"

	// ArchitecturePPC64X targets shared 64-bit PowerPC files compiled for both ppc64 and
	// ppc64le.
	ArchitecturePPC64X Architecture = "ppc64x"

	// ArchitectureS390X targets IBM Z 64-bit big-endian (s390x).
	ArchitectureS390X Architecture = "s390x"
)

var (
	// knownArchitectures lists every architecture the core names, in the order include paths
	// are rewritten for the target architecture.
	knownArchitectures = []Architecture{
		ArchitectureAMD64,
		ArchitectureARM64,
		ArchitectureWASM,
		ArchitecturePPC64LE,
		ArchitecturePPC64X,
		ArchitecturePPC64,
		ArchitectureS390X,
	}
)
