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

package asmgen_arch_amd64_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmamd64"
	"piko.sh/asmgen/asmgen_arch_amd64"
)

func emitAddInt32(e *asmgen.Emitter, _ asmgen.ArchitecturePort) {
	const width = 8
	e.Columned(width, asmamd64.OperationMove64Bits, "dst_base+0(FP), DI")
	e.Columned(width, asmamd64.OperationMove64Bits, "dst_len+8(FP), CX")
	e.Columned(width, asmamd64.OperationMove64Bits, "a_base+24(FP), SI")
	e.Columned(width, asmamd64.OperationMove64Bits, "b_base+48(FP), BX")
	e.Label("loop")
	e.Columned(width, asmamd64.OperationCompare64Bits, "CX, $4")
	e.Columned(width, asmamd64.OperationJumpIfLessSigned, "done")
	e.Columned(width, asmamd64.OperationMoveUnalignedInteger, "(SI), X0")
	e.Columned(width, asmamd64.OperationMoveUnalignedInteger, "(BX), X1")
	e.Columned(width, asmamd64.OperationAddPackedDoublewords, "X1, X0")
	e.Columned(width, asmamd64.OperationMoveUnalignedInteger, "X0, (DI)")
	for _, pointer := range []string{"SI", "BX", "DI"} {
		e.Columned(width, asmamd64.OperationAdd64Bits, "$16, "+pointer)
	}
	e.Columned(width, asmamd64.OperationSubtract64Bits, "$4, CX")
	e.Columned(width, asmamd64.OperationJump, "loop")
	e.Label("done")
	e.Instruction(asmamd64.OperationReturn)
}

func TestIntegerKernelMatchesTheGoldenFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		emit   func(e *asmgen.Emitter, architecture asmgen.ArchitecturePort)
		name   string
		golden string
	}{
		{name: "lane-wise add of int32 slices", golden: "add_int32_amd64.s", emit: emitAddInt32},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			group := asmgen.FileGroup[asmgen.ArchitecturePort]{
				BaseName:              "add_int32",
				OutputDir:             "out",
				BuildConstraint:       "!safe",
				ArchBuildConstraint:   nil,
				HeaderComment:         "",
				HeaderCommentFunction: nil,
				Includes:              []string{"textflag.h"},
				Architectures:         []asmgen.Architecture{asmgen.ArchitectureAMD64},
				Handlers: []asmgen.HandlerDefinition[asmgen.ArchitecturePort]{{
					CommentFunction: nil,
					Emit:            testCase.emit,
					Name:            "addInt32",
					Comment:         "addInt32 sets dst[i] = a[i] + b[i] for every whole vector of four lanes with SSE2.",
					FrameSize:       "$0-72",
					Flags:           "NOSPLIT",
					ArchFlags:       nil,
					ArchFrameSize:   nil,
					Architectures:   nil,
				}},
			}
			writer := asmgen.NewMemoryFileSystem()
			architectures := []asmgen.ArchitecturePort{asmgen_arch_amd64.New()}
			groups := []asmgen.FileGroup[asmgen.ArchitecturePort]{group}
			require.NoError(t, asmgen.GenerateFiles(t.Context(), writer, architectures, groups, nil, nil))
			generated, ok := writer.File(filepath.Join("out", testCase.golden))
			require.True(t, ok)
			golden, err := os.ReadFile(filepath.Join("testdata", testCase.golden))
			require.NoError(t, err)
			assert.Equal(t, string(golden), string(generated))
		})
	}
}
