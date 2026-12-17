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
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_s390x"
)

func TestValidatorRejectsS390XTraps(t *testing.T) {
	t.Parallel()

	z13 := asmgen_arch_s390x.New()
	z14 := asmgen_arch_s390x.New(asmgen_arch_s390x.WithFeatureLevel(asmgen_arch_s390x.FeatureZ14VXE))
	testCases := []struct {
		arch    *asmgen_arch_s390x.S390XArch
		name    string
		body    string
		wantErr string
	}{
		{name: "BVC rejected unconditionally", arch: z13, body: "\tBVC done\n", wantErr: "BRC $14"},
		{name: "PCALIGN rejected unconditionally", arch: z13, body: "\tPCALIGN $16\n", wantErr: "unsupported on s390x"},
		{name: "CMPBEQ immediate > 127", arch: z13, body: "\tCMPBEQ R2, $128, done\n", wantErr: "[-128, 127]"},
		{name: "CMPBLT immediate < -128", arch: z13, body: "\tCMPBLT R2, $-129, done\n", wantErr: "[-128, 127]"},
		{name: "CMPUBEQ immediate > 255", arch: z13, body: "\tCMPUBEQ R2, $256, done\n", wantErr: "[0, 255]"},
		{name: "CMPUBEQ negative immediate", arch: z13, body: "\tCMPUBEQ R2, $-1, done\n", wantErr: "[0, 255]"},
		{name: "4-operand CGIJ immediate > 127", arch: z13, body: "\tCGIJ $8, R2, $128, done\n", wantErr: "[-128, 127]"},
		{name: "4-operand CIJ immediate < -128", arch: z13, body: "\tCIJ $8, R2, $-129, done\n", wantErr: "[-128, 127]"},
		{name: "4-operand CLGIJ immediate > 255", arch: z13, body: "\tCLGIJ $8, R2, $256, done\n", wantErr: "[0, 255]"},
		{name: "4-operand CLIJ negative immediate", arch: z13, body: "\tCLIJ $8, R2, $-1, done\n", wantErr: "[0, 255]"},
		{name: "BRCTG writing g", arch: z13, body: "\tBRCTG g, loop\n", wantErr: "goroutine pointer"},
		{name: "BRCT writing LR", arch: z13, body: "\tBRCT LR, loop\n", wantErr: "link register"},
		{name: "VL displacement > 4095", arch: z13, body: "\tVL 4096(R2), V16\n", wantErr: "[0, 4095]"},
		{name: "VLEF displacement > 4095", arch: z13, body: "\tVLEF $0, 4096(R2), V16\n", wantErr: "[0, 4095]"},
		{name: "VST negative displacement", arch: z13, body: "\tVST V16, -16(R2)\n", wantErr: "[0, 4095]"},
		{name: "R0 as memory base", arch: z13, body: "\tMOVD 8(R0), R2\n", wantErr: "R0 as base"},
		{name: "MOVD load-address R0 base", arch: z13, body: "\tMOVD $16(R0), R2\n", wantErr: "R0 as base"},
		{name: "R0 as memory index", arch: z13, body: "\tMOVD 0(R2)(R0*1), R3\n", wantErr: "R0 as index"},
		{name: "R0 as shift count", arch: z13, body: "\tSLD R0, R2, R3\n", wantErr: "shift count"},
		{name: "R0 as vector shift count", arch: z13, body: "\tVESLG R0, V16, V17\n", wantErr: "shift count"},
		{name: "BR (R0) no-op", arch: z13, body: "\tBR (R0)\n", wantErr: "no-op"},
		{name: "BR R0 unparenthesised no-op", arch: z13, body: "\tBR R0\n", wantErr: "no-op"},
		{name: "VLVGG lane out of range", arch: z13, body: "\tVLVGG $2, R2, V16\n", wantErr: "lane 2 out of range [0, 1]; the element index is encoded unchanged"},
		{name: "VLGVG R0 index rejected", arch: z13, body: "\tVLGVG R0, V16, R2\n", wantErr: "cannot be R0"},
		{name: "R10 REGTMP rejected", arch: z13, body: "\tMOVD R2, R10\n", wantErr: "REGTMP"},
		{name: "R11 REGTMP2 rejected", arch: z13, body: "\tMOVD R11, R2\n", wantErr: "REGTMP2"},
		{name: "R13 spelling rejected", arch: z13, body: "\tMOVD 0(R13), R2\n", wantErr: "spelled g"},
		{name: "writing g rejected", arch: z13, body: "\tMOVD R2, g\n", wantErr: "goroutine pointer"},
		{name: "writing LR rejected", arch: z13, body: "\tMOVD R1, LR\n", wantErr: "writing LR clobbers the link register"},
		{name: "writing R14 rejected", arch: z13, body: "\tMOVD R1, R14\n", wantErr: "writing R14 clobbers the link register"},
		{name: "loading LR rejected", arch: z13, body: "\tMOVD 8(R2), LR\n", wantErr: "link register"},
		{name: "CSG writing g rejected", arch: z13, body: "\tCSG g, R2, (R3)\n", wantErr: "goroutine pointer"},
		{name: "LAAG writing g rejected", arch: z13, body: "\tLAAG R2, g, (R3)\n", wantErr: "goroutine pointer"},
		{name: "LMG spanning R10/R11 rejected", arch: z13, body: "\tLMG (R2), R8, R12\n", wantErr: "clobbers reserved R10"},
		{name: "LMG reaching LR rejected", arch: z13, body: "\tLMG (R2), R6, R14\n", wantErr: "link register R14"},
		{name: "LMG reaching R15 rejected", arch: z13, body: "\tLMG (R2), R6, R15\n", wantErr: "stack pointer R15"},
		{name: "LMG wrapping through R13 rejected", arch: z13, body: "\tLMG (R2), R12, R1\n", wantErr: "clobbers reserved R13"},
		{name: "LMG wrapping through R15 rejected", arch: z13, body: "\tLMG (R2), R12, R1\n", wantErr: "stack pointer R15"},
		{name: "LMY wrapping through R14 rejected", arch: z13, body: "\tLMY (R2), R14, R0\n", wantErr: "link register R14"},
		{name: "non-constant R15 write rejected", arch: z13, body: "\tMOVD R2, R15\n", wantErr: "stack pointer"},
		{name: "R15 load from memory rejected", arch: z13, body: "\tMOVD 8(R15), R15\n", wantErr: "stack pointer"},
		{name: "indexed R15 adjust rejected", arch: z13, body: "\tLAY -8(R15)(R2*1), R15\n", wantErr: "stack pointer"},
		{name: "register R15 add rejected", arch: z13, body: "\tADD R2, R15\n", wantErr: "stack pointer"},
		{name: "MOVHBR reg-to-reg rejected", arch: z13, body: "\tMOVHBR R2, R3\n", wantErr: "register-to-register"},
		{name: "FLOGR odd dest rejected", arch: z13, body: "\tFLOGR R2, R3\n", wantErr: "even GPR"},
		{name: "LARL odd offset rejected", arch: z13, body: "\tLARL $tbl<>+3(SB), R2\n", wantErr: "must be even"},
		{name: "LARL negative odd offset rejected", arch: z13, body: "\tLARL $tbl<>-3(SB), R2\n", wantErr: "must be even"},
		{name: "full vector then F store", arch: z13, body: "\tVL (R2), V3\n\tFMOVD F3, (R2)\n", wantErr: "F3 is read after line 1 wrote V3 as a full vector"},
		{name: "full vector then F accumulate", arch: z13, body: "\tVL (R2), V1\n\tFADD F3, F1\n", wantErr: "F1 is read after line 1 wrote V1"},
		{name: "full vector then F compare", arch: z13, body: "\tVAG V16, V17, V2\n\tFCMPU F2, F4\n", wantErr: "F2 is read after line 1 wrote V2"},
		{name: "VLM range then F read", arch: z13, body: "\tVLM (R2), V0, V8\n\tFADD F5, F1\n", wantErr: "F5 is read after line 1 wrote V5"},
		{name: "z14 VFMAXDB on z13 rejected", arch: z13, body: "\tVFMAXDB $0, V16, V17, V18\n", wantErr: "FeatureZ14VXE"},
		{name: "z14 WFMINDB on z13 rejected", arch: z13, body: "\tWFMINDB $0, V16, V17, V18\n", wantErr: "FeatureZ14VXE"},
		{name: "z14 KMA on z13 rejected", arch: z13, body: "\tKMA R2, R6, R4\n", wantErr: "FeatureZ14VXE"},
		{name: "z15 KDSA on z14 rejected", arch: z14, body: "\tKDSA R2, R4\n", wantErr: "FeatureZ15VXE2"},
		{name: "inline label BVC rejected", arch: z13, body: "loop: BVC done\n", wantErr: "BRC $14"},
		{name: "unspaced inline label BVC rejected", arch: z13, body: "loop:BVC done\n", wantErr: "BRC $14"},
		{name: "line comment with block start does not hide BVC", arch: z13, body: "\t// /* note\n\tBVC done\n", wantErr: "BRC $14"},
		{name: "semicolon BVC rejected", arch: z13, body: "\tMOVD R2, R3; BVC done\n", wantErr: "BRC $14"},
		{name: "macro-expanded CMPBEQ immediate > 127", arch: z13, body: "#define LIM (100+28)\n\tCMPBEQ R2, $LIM, done\n", wantErr: "[-128, 127]"},
		{name: "constant expression VL displacement > 4095", arch: z13, body: "\tVL (4090+10)(R2), V16\n", wantErr: "[0, 4095]"},
		{name: "unresolved include", arch: z13, body: "#include \"missing.h\"\n\tBVC done\n", wantErr: "include file not found"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			err := testCase.arch.ValidateHandler(t.Context(), "bad", testCase.body)
			require.ErrorIs(t, err, asmgen.ErrHandlerValidation)
			assert.ErrorContains(t, err, testCase.wantErr)
		})
	}
}

func TestValidatorAcceptsValidS390XBodies(t *testing.T) {
	t.Parallel()

	z13 := asmgen_arch_s390x.New()
	z14 := asmgen_arch_s390x.New(asmgen_arch_s390x.WithFeatureLevel(asmgen_arch_s390x.FeatureZ14VXE))
	testCases := []struct {
		arch *asmgen_arch_s390x.S390XArch
		name string
		body string
	}{
		{name: "mixed handler", arch: z14, body: `// valid handler
/* block comment mentioning BVC and R10 */
loop:
	MOVD $-80(R15), R15
	ADD $-16, R15, R15
	SUB $16, R15
	LA 8(R15), R15
	LAY -8(R15), R15
	MOVD 8(g), R2
	MOVD $127, R0
	CMPBEQ R2, $127, done
	CMPUBEQ R2, $255, done
	CGIJ $8, R2, $127, done
	CLGIJ $8, R2, $255, done
	BRC $14, done
	BRCTG R3, loop
	FMOVD (R2), F0
	VL 4095(R2), V1
	VST V16, (R2)
	VLVGG $1, R2, V16
	VFMAXDB $0, V16, V17, V18
	FLOGR R2, R4
	LARL $tbl<>+2(SB), R6
	LMG (R2), R6, R9
	KMCTR R2, R6, R4
	ADD $16, R15
	MOVD $80(R15), R15
done:
	RET
`},
		{name: "F and W-form V mixing as in Go's math/exp_s390x.s", arch: z13, body: `	FMOVD 72(R5), F6
	FMOVD 0(R1), F2
	WFMSDB V0, V6, V2, V6
	FMOVD 64(R5), F4
	FADD F6, F2
	FMOVD 56(R5), F1
	FMADD F4, F2, F0
	WFMADB V2, V1, V0, V2
	FMUL F0, F0
	WFCEDBS V2, V2, V4
	LGDR F6, R1
	FMOVD F0, ret+8(FP)
	RET
`},
		{name: "F write then full vector write of the alias", arch: z13, body: "\tFMOVD (R2), F3\n\tVL (R2), V3\n\tVST V3, (R4)\n"},
		{name: "full vector write then F reload", arch: z13, body: "\tVL (R2), V3\n\tFMOVD (R4), F3\n\tFMOVD F3, (R5)\n"},
		{name: "full vector write then element insert", arch: z13, body: "\tVL (R2), V3\n\tVLEG $0, (R4), V3\n\tFMOVD F3, (R5)\n"},
		{name: "full vector write then W-form write", arch: z13, body: "\tVL (R2), V3\n\tWFADB V1, V2, V3\n\tFMOVD F3, (R5)\n"},
		{name: "full vector write of V16 then F0 read", arch: z13, body: "\tVL (R2), V16\n\tFMOVD F0, (R5)\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, testCase.arch.ValidateHandler(t.Context(), "valid", testCase.body))
		})
	}
}

func TestValidatorReportsParseFailuresOnce(t *testing.T) {
	t.Parallel()

	err := asmgen_arch_s390x.New().ValidateHandler(t.Context(), "include", "#include \"missing.h\"\n\tRET\n")
	require.ErrorIs(t, err, asmgen.ErrHandlerValidation)
	assert.Equal(t, 1, strings.Count(err.Error(), asmgen.ErrHandlerValidation.Error()))
}

func TestValidatorStopsWhenContextIsCancelled(t *testing.T) {
	t.Parallel()

	cause := errors.New("stopped by caller")
	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(cause)
	err := asmgen_arch_s390x.New().ValidateHandler(ctx, "cancelled", "\tRET\n")
	require.ErrorIs(t, err, asmgen.ErrCancelled)
	require.ErrorIs(t, err, cause)
}
