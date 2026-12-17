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

package asmgen_arch_ppc64_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_ppc64"
	"piko.sh/asmgen/asmppc64"
)

func emitAddInt32(e *asmgen.Emitter, arch *asmgen_arch_ppc64.PPC64Arch) {
	const width = 8
	e.Columned(width, asmppc64.OperationMove64Bits, "dst_base+0(FP), R3")
	e.Columned(width, asmppc64.OperationMove64Bits, "dst_len+8(FP), R6")
	e.Columned(width, asmppc64.OperationMove64Bits, "a_base+24(FP), R4")
	e.Columned(width, asmppc64.OperationMove64Bits, "b_base+48(FP), R5")
	e.Label("loop")
	e.Columned(width, asmppc64.OperationCompare64Bits, "R6, $4")
	arch.BranchIf(e, asmgen_arch_ppc64.ConditionLess, "done")
	arch.LoadVector128(e, "R4", "", "V0")
	arch.LoadVector128(e, "R5", "", "V1")
	e.Columned(width, asmppc64.OperationVectorAddWord, "V0, V1, V2")
	arch.StoreVector128(e, "V2", "V3", "R3", "")
	for _, pointer := range []string{"R3", "R4", "R5"} {
		e.Columned(width, asmppc64.OperationAdd, "$16, "+pointer+", "+pointer)
	}
	e.Columned(width, asmppc64.OperationAdd, "$-4, R6, R6")
	arch.UnconditionalBranch(e, "loop")
	e.Label("done")
	arch.Return(e)
}

func TestIntegerKernelMatchesTheGoldenFiles(t *testing.T) {
	t.Parallel()

	group := asmgen.FileGroup[*asmgen_arch_ppc64.PPC64Arch]{
		BaseName:              "add_int32",
		OutputDir:             "out",
		BuildConstraint:       "!safe",
		ArchBuildConstraint:   nil,
		HeaderComment:         "",
		HeaderCommentFunction: nil,
		Includes:              []string{"textflag.h"},
		Architectures:         []asmgen.Architecture{asmgen.ArchitecturePPC64LE, asmgen.ArchitecturePPC64},
		Handlers: []asmgen.HandlerDefinition[*asmgen_arch_ppc64.PPC64Arch]{{
			CommentFunction: nil,
			Emit:            emitAddInt32,
			Name:            "addInt32",
			Comment:         "",
			FrameSize:       "$0-72",
			Flags:           "NOSPLIT",
			ArchFlags:       nil,
			ArchFrameSize:   nil,
			Architectures:   nil,
		}},
	}
	writer := asmgen.NewMemoryFileSystem()
	architectures := []*asmgen_arch_ppc64.PPC64Arch{asmgen_arch_ppc64.NewLittleEndian(), asmgen_arch_ppc64.NewBigEndian()}
	require.NoError(t, asmgen.GenerateFiles(t.Context(), writer, architectures, []asmgen.FileGroup[*asmgen_arch_ppc64.PPC64Arch]{group}, nil, nil))

	for _, goldenName := range []string{"add_int32_ppc64le.s", "add_int32_ppc64.s"} {
		t.Run(goldenName, func(t *testing.T) {
			t.Parallel()
			generated, ok := writer.File(filepath.Join("out", goldenName))
			require.True(t, ok)
			golden, err := os.ReadFile(filepath.Join("testdata", goldenName))
			require.NoError(t, err)
			assert.Equal(t, string(golden), string(generated))
		})
	}
}
