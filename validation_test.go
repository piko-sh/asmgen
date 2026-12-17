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
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateGenerationRejectsMalformedInputs(t *testing.T) {
	t.Parallel()

	emitHeader := func([]ArchitecturePort) string { return "" }
	testCases := []struct {
		wantIs        error
		mutate        func(group *FileGroup[*testArch])
		name          string
		architectures []*testArch
		headers       []HeaderFile
		goFiles       []GoFile
	}{
		{name: "no architectures", architectures: []*testArch{}, wantIs: ErrEmptyArchitectures},
		{name: "nil architecture", architectures: []*testArch{nil}, wantIs: ErrUnknownArchitecture},
		{
			name:          "unknown architecture",
			architectures: []*testArch{{architecture: "riscv64", constraint: ""}},
			wantIs:        ErrUnknownArchitecture,
		},
		{name: "duplicate architecture", architectures: []*testArch{newAMD64Arch(), newAMD64Arch()}, wantIs: ErrUnknownArchitecture},
		{name: "empty base name", mutate: func(group *FileGroup[*testArch]) { group.BaseName = "" }, wantIs: ErrInvalidName},
		{name: "base name with separator", mutate: func(group *FileGroup[*testArch]) { group.BaseName = "a/b" }, wantIs: ErrInvalidName},
		{name: "base name climbing out", mutate: func(group *FileGroup[*testArch]) { group.BaseName = ".." }, wantIs: ErrInvalidName},
		{name: "absolute output directory", mutate: func(group *FileGroup[*testArch]) { group.OutputDir = "/etc" }, wantIs: ErrInvalidPath},
		{name: "escaping output directory", mutate: func(group *FileGroup[*testArch]) { group.OutputDir = "../x" }, wantIs: ErrInvalidPath},
		{
			name:   "empty group restriction",
			mutate: func(group *FileGroup[*testArch]) { group.Architectures = []Architecture{} },
			wantIs: ErrEmptyArchitectures,
		},
		{
			name:   "unknown group restriction",
			mutate: func(group *FileGroup[*testArch]) { group.Architectures = []Architecture{"mips"} },
			wantIs: ErrUnknownArchitecture,
		},
		{
			name:   "unknown constraint override",
			mutate: func(group *FileGroup[*testArch]) { group.ArchBuildConstraint = map[Architecture]string{"mips": "x"} },
			wantIs: ErrUnknownArchitecture,
		},
		{name: "empty handler name", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Name = "" }, wantIs: ErrInvalidName},
		{name: "handler name with space", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Name = "a b" }, wantIs: ErrInvalidName},
		{name: "handler name starting with digit", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Name = "1noop" }, wantIs: ErrInvalidName},
		{name: "handler name with comma", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Name = "noop,NOSPLIT" }, wantIs: ErrInvalidName},
		{name: "handler name with semicolon", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Name = "a;RET" }, wantIs: ErrInvalidName},
		{name: "handler name that is a keyword", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Name = "func" }, wantIs: ErrInvalidName},
		{name: "handler name that is only a suffix", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Name = "<>" }, wantIs: ErrInvalidName},
		{name: "handler name with a misplaced suffix", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Name = "a<>b" }, wantIs: ErrInvalidName},
		{
			name:   "handler comment with build directive",
			mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Comment = "first\n//go:build ignore" },
			wantIs: ErrInvalidOption,
		},
		{
			name:   "group header comment with legacy build directive",
			mutate: func(group *FileGroup[*testArch]) { group.HeaderComment = "//+build ignore" },
			wantIs: ErrInvalidOption,
		},
		{name: "handler flags with newline", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Flags = "NOSPLIT\nRET" }, wantIs: ErrInvalidOption},
		{name: "handler frame size with newline", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].FrameSize = "$0\nRET" }, wantIs: ErrInvalidOption},
		{name: "include with quote", mutate: func(group *FileGroup[*testArch]) { group.Includes = []string{`foo"bar.h`} }, wantIs: ErrInvalidPath},
		{name: "empty include", mutate: func(group *FileGroup[*testArch]) { group.Includes = []string{""} }, wantIs: ErrInvalidPath},
		{name: "duplicate architecture in restriction", mutate: func(group *FileGroup[*testArch]) {
			group.Architectures = []Architecture{ArchitectureAMD64, ArchitectureAMD64}
		}, wantIs: ErrUnknownArchitecture},
		{name: "build constraint with newline", mutate: func(group *FileGroup[*testArch]) { group.BuildConstraint = "!safe\n// injected" }, wantIs: ErrInvalidOption},
		{name: "missing handler emit", mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Emit = nil }, wantIs: ErrMissingEmit},
		{
			name:   "empty handler restriction",
			mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].Architectures = []Architecture{} },
			wantIs: ErrEmptyArchitectures,
		},
		{
			name:   "unknown flags override",
			mutate: func(group *FileGroup[*testArch]) { group.Handlers[0].ArchFlags = map[Architecture]string{"mips": ""} },
			wantIs: ErrUnknownArchitecture,
		},
		{
			name: "unknown frame override",
			mutate: func(group *FileGroup[*testArch]) {
				group.Handlers[0].ArchFrameSize = map[Architecture]string{"mips": ""}
			},
			wantIs: ErrUnknownArchitecture,
		},
		{
			name:   "duplicate handler",
			mutate: func(group *FileGroup[*testArch]) { group.Handlers = append(group.Handlers, group.Handlers[0]) },
			wantIs: ErrDuplicateHandler,
		},
		{
			name:    "header claims an assembly path",
			headers: []HeaderFile{{Name: "foo_amd64.s", Dir: "out", Emit: emitHeader}},
			wantIs:  ErrDuplicateOutput,
		},
		{name: "header without emit", headers: []HeaderFile{{Name: "a.h", Dir: "out", Emit: nil}}, wantIs: ErrMissingEmit},
		{
			name: "header with both emit functions",
			headers: []HeaderFile{{Name: "a.h", Dir: "out", Emit: emitHeader, EmitWithError: func([]ArchitecturePort) (string, error) {
				return "", nil
			}}},
			wantIs: ErrInvalidOption,
		},
		{name: "malformed build constraint", mutate: func(group *FileGroup[*testArch]) { group.BuildConstraint = "a ||" }, wantIs: ErrInvalidOption},
		{
			name: "malformed constraint override",
			mutate: func(group *FileGroup[*testArch]) {
				group.ArchBuildConstraint = map[Architecture]string{ArchitectureAMD64: "!"}
			},
			wantIs: ErrInvalidOption,
		},
		{name: "header with bad name", headers: []HeaderFile{{Name: "", Dir: "out", Emit: emitHeader}}, wantIs: ErrInvalidName},
		{name: "go file escaping", goFiles: []GoFile{{Name: "a.go", Dir: "../up", Emit: emitHeader}}, wantIs: ErrInvalidPath},
		{
			name: "two go files share a path",
			goFiles: []GoFile{
				{Name: "a.go", Dir: "out", Emit: emitHeader},
				{Name: "a.go", Dir: "out", Emit: emitHeader},
			},
			wantIs: ErrDuplicateOutput,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			group := minimalGroup("foo")
			if testCase.mutate != nil {
				testCase.mutate(&group)
			}
			architectures := testCase.architectures
			if architectures == nil {
				architectures = []*testArch{newAMD64Arch()}
			}
			_, err := validateAndResolveGeneration(architectures, []FileGroup[*testArch]{group}, testCase.headers, testCase.goFiles)
			require.ErrorIs(t, err, testCase.wantIs)
			require.ErrorIs(t, GenerateFiles(t.Context(), NewMemoryFileSystem(), architectures, []FileGroup[*testArch]{group}, testCase.headers, testCase.goFiles), testCase.wantIs)
		})
	}
}

func TestValidateGenerationRejectsGroupsSharingAnOutput(t *testing.T) {
	t.Parallel()

	groups := []FileGroup[*testArch]{minimalGroup("same"), minimalGroup("same")}
	_, err := validateAndResolveGeneration([]*testArch{newAMD64Arch()}, groups, nil, nil)
	require.ErrorIs(t, err, ErrDuplicateOutput)
}

func TestValidateGenerationAcceptsValidInputs(t *testing.T) {
	t.Parallel()

	first := minimalGroup("first")
	first.OutputDir = ""
	first.Handlers[0].Name = "firstOp"
	second := minimalGroup("second")
	second.OutputDir = "."
	second.Handlers[0].Name = "secondOp"
	second.Handlers = append(second.Handlers, HandlerDefinition[*testArch]{
		Name:          "secondOp",
		Emit:          func(e *Emitter, _ *testArch) { e.Instruction("RET") },
		Architectures: []Architecture{ArchitectureARM64},
	})
	second.Handlers[0].Architectures = []Architecture{ArchitectureAMD64}
	headers := []HeaderFile{{Name: "a.h", Dir: "", Emit: func([]ArchitecturePort) string { return "" }}}
	_, err := validateAndResolveGeneration([]*testArch{newAMD64Arch(), newARM64Arch()}, []FileGroup[*testArch]{first, second}, headers, nil)
	require.NoError(t, err, "a handler name may repeat when each copy targets a different architecture")
}

func TestValidateGenerationRejectsOverlappingPPC64Targets(t *testing.T) {
	t.Parallel()

	ppc64LE := &testArch{architecture: ArchitecturePPC64LE, constraint: " && ppc64le"}
	ppc64BE := &testArch{architecture: ArchitecturePPC64, constraint: " && ppc64"}
	ppc64X := &testArch{architecture: ArchitecturePPC64X, constraint: " && (ppc64 || ppc64le)"}

	t.Run("same group targeting ppc64x and ppc64le", func(t *testing.T) {
		t.Parallel()
		_, err := validateAndResolveGeneration([]*testArch{ppc64X, ppc64LE}, []FileGroup[*testArch]{minimalGroup("foo")}, nil, nil)
		require.ErrorIs(t, err, ErrOverlappingArchitecture)
	})

	t.Run("same group targeting ppc64x and ppc64", func(t *testing.T) {
		t.Parallel()
		_, err := validateAndResolveGeneration([]*testArch{ppc64X, ppc64BE}, []FileGroup[*testArch]{minimalGroup("foo")}, nil, nil)
		require.ErrorIs(t, err, ErrOverlappingArchitecture)
	})

	t.Run("restriction combining ppc64x and ppc64le", func(t *testing.T) {
		t.Parallel()
		group := minimalGroup("foo")
		group.Architectures = []Architecture{ArchitecturePPC64X, ArchitecturePPC64LE}
		_, err := validateAndResolveGeneration([]*testArch{ppc64X}, []FileGroup[*testArch]{group}, nil, nil)
		require.ErrorIs(t, err, ErrOverlappingArchitecture)
	})

	t.Run("separate groups may use ppc64x and ppc64le independently", func(t *testing.T) {
		t.Parallel()
		shared := minimalGroup("scalar")
		shared.Handlers[0].Name = "scalarOp"
		shared.Architectures = []Architecture{ArchitecturePPC64X}
		split := minimalGroup("simd")
		split.Handlers[0].Name = "simdOp"
		split.Architectures = []Architecture{ArchitecturePPC64LE, ArchitecturePPC64}
		_, err := validateAndResolveGeneration([]*testArch{ppc64X, ppc64LE, ppc64BE}, []FileGroup[*testArch]{shared, split}, nil, nil)
		require.NoError(t, err)
	})

	t.Run("cross-group duplicate symbol across ppc64x and ppc64le is rejected", func(t *testing.T) {
		t.Parallel()
		shared := minimalGroup("scalar")
		shared.Architectures = []Architecture{ArchitecturePPC64X}
		split := minimalGroup("simd")
		split.Architectures = []Architecture{ArchitecturePPC64LE}
		_, err := validateAndResolveGeneration([]*testArch{ppc64X, ppc64LE}, []FileGroup[*testArch]{shared, split}, nil, nil)
		require.ErrorIs(t, err, ErrDuplicateHandler)
	})

	t.Run("same symbol in different build constraints is allowed", func(t *testing.T) {
		t.Parallel()
		fast := minimalGroup("fast")
		fast.BuildConstraint = "avx2"
		fallback := minimalGroup("fallback")
		fallback.BuildConstraint = "!avx2"
		_, err := validateAndResolveGeneration([]*testArch{newAMD64Arch()}, []FileGroup[*testArch]{fast, fallback}, nil, nil)
		require.NoError(t, err)
	})
}

func TestValidateGenerationDetectsSymbolsSharedAcrossBuildConstraints(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		first       string
		second      string
		expectClash bool
	}{
		{name: "no constraint and a constraint overlap", first: "", second: "avx2", expectClash: true},
		{name: "reordered conjunctions overlap", first: "a&&b", second: "b && a", expectClash: true},
		{name: "unrelated tags overlap", first: "avx2", second: "sse4", expectClash: true},
		{name: "a tag and its negation are disjoint", first: "avx2", second: "!avx2", expectClash: false},
		{name: "a conjunction and its negation are disjoint", first: "!(a && b)", second: "a&&b", expectClash: false},
		{name: "different operating systems are disjoint", first: "linux", second: "darwin", expectClash: false},
		{name: "an implied operating system overlaps", first: "linux", second: "android", expectClash: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			first := minimalGroup("first")
			first.BuildConstraint = testCase.first
			second := minimalGroup("second")
			second.BuildConstraint = testCase.second
			_, err := validateAndResolveGeneration([]*testArch{newAMD64Arch()}, []FileGroup[*testArch]{first, second}, nil, nil)
			if testCase.expectClash {
				require.ErrorIs(t, err, ErrDuplicateHandler)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestIsDataSymbol(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		symbol   string
		expected bool
	}{
		{symbol: "mask<>", expected: true},
		{symbol: "table", expected: true},
		{symbol: "\u00b7table", expected: true},
		{symbol: "runtime\u00b7memmove", expected: true},
		{symbol: "pkg.name", expected: true},
		{symbol: "_private<>", expected: true},
		{symbol: "", expected: false},
		{symbol: "<>", expected: false},
		{symbol: "a;RET", expected: false},
		{symbol: "a b", expected: false},
		{symbol: "a<>b", expected: false},
		{symbol: "1table", expected: false},
		{symbol: ".table", expected: false},
		{symbol: "t(SB)", expected: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.symbol, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, testCase.expected, isDataSymbol(testCase.symbol))
		})
	}
}
