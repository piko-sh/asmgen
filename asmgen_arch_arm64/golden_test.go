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

package asmgen_arch_arm64_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmarm64"
	"piko.sh/asmgen/asmgen_arch_arm64"
)

func emitAddInt32(e *asmgen.Emitter, _ asmgen.ArchitecturePort) {
	const width = 5
	e.Columned(width, asmarm64.OperationMove64Bits, "dst_base+0(FP), R0")
	e.Columned(width, asmarm64.OperationMove64Bits, "dst_len+8(FP), R3")
	e.Columned(width, asmarm64.OperationMove64Bits, "a_base+24(FP), R1")
	e.Columned(width, asmarm64.OperationMove64Bits, "b_base+48(FP), R2")
	e.Label("loop")
	e.Columned(width, asmarm64.OperationCompare, "$4, R3")
	e.Columned(width, asmarm64.OperationBranchIfLessSigned, "done")
	e.Columned(width, asmarm64.OperationVectorLoadSingle, "(R1), [V0.S4]")
	e.Columned(width, asmarm64.OperationVectorLoadSingle, "(R2), [V1.S4]")
	e.Columned(width, asmarm64.OperationVectorAdd, "V1.S4, V0.S4, V2.S4")
	e.Columned(width, asmarm64.OperationVectorStoreSingle, "[V2.S4], (R0)")
	for _, pointer := range []string{"R0", "R1", "R2"} {
		e.Columned(width, asmarm64.OperationAdd, "$16, "+pointer)
	}
	e.Columned(width, asmarm64.OperationSubtract, "$4, R3")
	e.Columned(width, asmarm64.OperationBranch, "loop")
	e.Label("done")
	e.Instruction(asmarm64.OperationReturn)
}

func TestIntegerKernelMatchesTheGoldenFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		emit   func(e *asmgen.Emitter, architecture asmgen.ArchitecturePort)
		name   string
		golden string
	}{
		{name: "lane-wise add of int32 slices", golden: "add_int32_arm64.s", emit: emitAddInt32},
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
				Architectures:         []asmgen.Architecture{asmgen.ArchitectureARM64},
				Handlers: []asmgen.HandlerDefinition[asmgen.ArchitecturePort]{{
					CommentFunction: nil,
					Emit:            testCase.emit,
					Name:            "addInt32",
					Comment:         "addInt32 sets dst[i] = a[i] + b[i] for every whole vector of four lanes with NEON.",
					FrameSize:       "$0-72",
					Flags:           "NOSPLIT",
					ArchFlags:       nil,
					ArchFrameSize:   nil,
					Architectures:   nil,
				}},
			}
			writer := asmgen.NewMemoryFileSystem()
			architectures := []asmgen.ArchitecturePort{asmgen_arch_arm64.New()}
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
