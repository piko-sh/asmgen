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
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_s390x"
	"piko.sh/asmgen/asms390x"
)

func emitAddInt32(e *asmgen.Emitter, arch *asmgen_arch_s390x.S390XArch) {
	const width = 8
	e.Columned(width, asms390x.OperationMove64Bits, "dst_base+0(FP), R2")
	e.Columned(width, asms390x.OperationMove64Bits, "dst_len+8(FP), R5")
	e.Columned(width, asms390x.OperationMove64Bits, "a_base+24(FP), R3")
	e.Columned(width, asms390x.OperationMove64Bits, "b_base+48(FP), R4")
	e.Label("loop")
	e.Columned(width, asms390x.OperationCompareBranchLess, "R5, $4, done")
	e.Columned(width, asms390x.OperationVectorLoad, "(R3), V16")
	e.Columned(width, asms390x.OperationVectorLoad, "(R4), V17")
	e.Columned(width, asms390x.OperationVectorAddWord, "V16, V17, V18")
	e.Columned(width, asms390x.OperationVectorStore, "V18, (R2)")
	for _, pointer := range []string{"R2", "R3", "R4"} {
		e.Columned(width, asms390x.OperationAdd64Bits, "$16, "+pointer)
	}
	e.Columned(width, asms390x.OperationAdd64Bits, "$-4, R5")
	arch.UnconditionalBranch(e, "loop")
	e.Label("done")
	arch.Return(e)
}

func TestIntegerKernelMatchesTheGoldenFile(t *testing.T) {
	t.Parallel()

	group := asmgen.FileGroup[*asmgen_arch_s390x.S390XArch]{
		BaseName:              "add_int32",
		OutputDir:             "out",
		BuildConstraint:       "!safe",
		ArchBuildConstraint:   nil,
		HeaderComment:         "",
		HeaderCommentFunction: nil,
		Includes:              []string{"textflag.h"},
		Architectures:         []asmgen.Architecture{asmgen.ArchitectureS390X},
		Handlers: []asmgen.HandlerDefinition[*asmgen_arch_s390x.S390XArch]{{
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
	architectures := []*asmgen_arch_s390x.S390XArch{asmgen_arch_s390x.New()}
	require.NoError(t, asmgen.GenerateFiles(t.Context(), writer, architectures, []asmgen.FileGroup[*asmgen_arch_s390x.S390XArch]{group}, nil, nil))

	generated, ok := writer.File(filepath.Join("out", "add_int32_s390x.s"))
	require.True(t, ok)
	golden, err := os.ReadFile(filepath.Join("testdata", "add_int32_s390x.s"))
	require.NoError(t, err)
	assert.Equal(t, string(golden), string(generated))
}
