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
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_ppc64"
)

func TestValidatorRejectsPPC64Traps(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		arch    *asmgen_arch_ppc64.PPC64Arch
		name    string
		body    string
		wantErr string
	}{
		{name: "RLWINM forbidden", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tRLWINM $4, R3, $0xff, R4\n", wantErr: "RLWNM"},
		{name: "MTCTR forbidden", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMTCTR R3\n", wantErr: "MOVD Rx, CTR"},
		{name: "BLO forbidden", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tBLO done\n", wantErr: "CMPU followed by BLT"},
		{name: "R31 read rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD R31, R3\n", wantErr: "REGTMP"},
		{name: "R31 indexed rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD (R3)(R31), R4\n", wantErr: "REGTMP"},
		{name: "R2 write rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD R3, R2\n", wantErr: "TOC/SB"},
		{name: "R13 write rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD R3, R13\n", wantErr: "TLS"},
		{name: "R30 write rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD R3, R30\n", wantErr: "goroutine"},
		{name: "g write rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD R3, g\n", wantErr: "goroutine"},
		{name: "R1 non-constant write rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD R3, R1\n", wantErr: "stack pointer"},
		{name: "BRD writing R0 rejected", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), body: "\tBRD R3, R0\n", wantErr: "zero-register"},
		{name: "BRD writing R2 rejected", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), body: "\tBRD R3, R2\n", wantErr: "TOC/SB"},
		{name: "R0 non-zero write rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD $1, R0\n", wantErr: "zero-register"},
		{name: "R0 base rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD 8(R0), R3\n", wantErr: "R0 as base"},
		{name: "R0 first in indexed rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD (R0)(R3), R4\n", wantErr: "write (R3)(R0)"},
		{name: "MOVDU same base and target rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVDU 8(R3), R3\n", wantErr: "updated base"},
		{name: "MOVDU reserved base rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVDU 8(R2), R4\n", wantErr: "reserved register"},
		{name: "MOVDU indexed R0 update rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVDU (R3)(R0), R4\n", wantErr: "cannot update R0"},
		{name: "MOVDU unaligned DS-form disp", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVDU 2(R3), R4\n", wantErr: "multiple of 4"},
		{name: "MOVWU D-form load rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVWU 4(R3), R4\n", wantErr: "no D-form load"},
		{name: "DS-form unaligned disp on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD 2(R3), R4\n", wantErr: "multiple of 4"},
		{name: "DS-form unaligned large disp on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD 40002(R3), R4\n", wantErr: "multiple of 4"},
		{name: "DS-form unaligned large negative disp on POWER9", arch: asmgen_arch_ppc64.NewBigEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tMOVD -40002(R3), R4\n", wantErr: "multiple of 4"},
		{name: "MOVW load unaligned large disp on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVW 40002(R3), R4\n", wantErr: "multiple of 4"},
		{name: "DS-form unaligned disp even on POWER10", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), body: "\tMOVD 2(R3), R4\n", wantErr: "multiple of 4"},
		{name: "MOVW load unaligned DS-form disp", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVW 2(R3), R4\n", wantErr: "multiple of 4"},
		{name: "DQ-form unaligned disp", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tLXV 8(R3), V1\n", wantErr: "multiple of 16"},
		{name: "LXVP unaligned DQ-form disp", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), body: "\tLXVP 8(R3), VS2\n", wantErr: "multiple of 16"},
		{name: "LXVP V* spelling rejected", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), body: "\tLXVP 0(R3), V2\n", wantErr: "VS0-VS62"},
		{name: "MOVDBR displaced operand rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVDBR 8(R3), R4\n", wantErr: "zero-displacement or indexed"},
		{name: "LXVX parenthesised operand rejected", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tLXVX (R3)(R0), V1\n", wantErr: "separate register operands"},
		{name: "LXVL R0 base rejected", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tLXVL R0, R4, V1\n", wantErr: "R0 as base"},
		{name: "PCALIGN invalid value", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tPCALIGN $128\n", wantErr: "$8, $16, $32 or $64"},
		{name: "RLDCL immediate shift rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tRLDCL $8, R3, $0xff, R4\n", wantErr: "RLDICL"},
		{name: "RLDCLCC immediate shift rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tRLDCLCC $8, R3, $0xff, R4\n", wantErr: "RLDICL"},
		{name: "RLDCLCC register shift rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tRLDCLCC R3, R4, $0xff, R5\n", wantErr: "RLDICLCC"},
		{name: "RLWNM wrapping literal mask", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tRLWNM $4, R3, $0xf000000f, R4\n", wantErr: "upper 32 bits"},
		{name: "RLWNM negative wrapping mask", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tRLWNM $4, R3, $-255, R4\n", wantErr: "upper 32 bits"},
		{name: "RLWMI wrapping mb > me", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tRLWMI $4, R3, $28, $3, R4\n", wantErr: "upper 32 bits"},
		{name: "SLD immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tSLD $64, R3, R4\n", wantErr: "[0, 63]"},
		{name: "SLDCC immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tSLDCC $64, R3, R4\n", wantErr: "[0, 63]"},
		{name: "SLW immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tSLW $32, R3, R4\n", wantErr: "[0, 31]"},
		{name: "SRAWCC immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tSRAWCC $32, R3, R4\n", wantErr: "[0, 31]"},
		{name: "VSPLTISB immediate too high", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVSPLTISB $16, V1\n", wantErr: "[-16, 15]"},
		{name: "VSPLTISH immediate too low", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVSPLTISH $-17, V1\n", wantErr: "[-16, 15]"},
		{name: "VSPLTISW immediate too high", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVSPLTISW $255, V1\n", wantErr: "[-16, 15]"},
		{name: "VSLDOI immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVSLDOI $16, V1, V2, V3\n", wantErr: "[0, 15]"},
		{name: "VSPLTB immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVSPLTB $16, V1, V2\n", wantErr: "[0, 15]"},
		{name: "VSPLTH immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVSPLTH $8, V1, V2\n", wantErr: "[0, 7]"},
		{name: "VSPLTW immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVSPLTW $4, V1, V2\n", wantErr: "[0, 3]"},
		{name: "XXSPLTW immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tXXSPLTW VS1, $4, VS2\n", wantErr: "[0, 3]"},
		{name: "XXPERMDI immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tXXPERMDI VS1, VS2, $4, VS3\n", wantErr: "[0, 3]"},
		{name: "XXSLDWI immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tXXSLDWI VS1, VS2, $4, VS3\n", wantErr: "[0, 3]"},
		{name: "XXSPLTIB immediate out of range", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tXXSPLTIB $256, VS1\n", wantErr: "[0, 255]"},
		{name: "reversed CMP immediate first", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tCMP $0, R3\n", wantErr: "CMP R3, $0"},
		{name: "POWER9 op on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tCNTTZD R3, R4\n", wantErr: "requires power9"},
		{name: "POWER10 op on POWER9", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tBRD R3, R4\n", wantErr: "requires power10"},
		{name: "CMPEQB on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tCMPEQB R3, R4, CR1\n", wantErr: "requires power9"},
		{name: "SETB on POWER8", arch: asmgen_arch_ppc64.NewBigEndian(), body: "\tSETB CR1, R3\n", wantErr: "requires power9"},
		{name: "XXBRD on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tXXBRD VS1, VS2\n", wantErr: "requires power9"},
		{name: "MADDLD on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMADDLD R3, R4, R5, R6\n", wantErr: "requires power9"},
		{name: "VCMPNEB on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVCMPNEB V1, V2, V3\n", wantErr: "requires power9"},
		{name: "XSMAXJDP on POWER8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tXSMAXJDP VS1, VS2, VS3\n", wantErr: "requires power9"},
		{name: "VDIVSD on POWER9", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tVDIVSD V1, V2, V3\n", wantErr: "requires power10"},
		{name: "PDEPD on POWER9", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tPDEPD R3, R4, R5\n", wantErr: "requires power10"},
		{name: "LR write rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD R3, LR\n", wantErr: "link register"},
		{name: "SUB register from R1 rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tSUB R3, R1\n", wantErr: "stack pointer"},
		{name: "VPERMR on BE", arch: asmgen_arch_ppc64.NewBigEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tVPERMR V1, V2, V3, V4\n", wantErr: "big-endian"},
		{name: "DATA /8 on shared ppc64x", arch: asmgen_arch_ppc64.NewShared(), body: "DATA tbl<>+0(SB)/8, $0x1\n", wantErr: "endian-dependent"},
		{name: "DATA /4 on shared ppc64x", arch: asmgen_arch_ppc64.NewShared(), body: "DATA tbl<>+0(SB)/4, $0x1\n", wantErr: "endian-dependent"},
		{name: "DWORD on shared ppc64x", arch: asmgen_arch_ppc64.NewShared(), body: "\tDWORD $0x1\n", wantErr: "endian-dependent"},
		{name: "F* on VSX-only LXVD2X", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tLXVD2X (R3)(R0), F1\n", wantErr: "rejects F*"},
		{name: "F* on VSX-only MTVSRDD", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: "\tMTVSRDD R3, R4, F1\n", wantErr: "rejects F*"},
		{name: "mixed F* and V*", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tXXLOR F1, V1, V2\n", wantErr: "mixes F*"},
		{name: "VS* on VMX-only VPERM", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tVPERM VS1, V2, V3, V4\n", wantErr: "VMX instruction"},
		{name: "odd VS on LXVP", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), body: "\tLXVP 0(R3), VS3\n", wantErr: "even-numbered"},
		{name: "same-line label does not hide R31", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "loop: MOVD R31, R4\n", wantErr: "REGTMP"},
		{name: "unspaced inline label does not hide R31", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "loop:MOVD R31, R4\n", wantErr: "REGTMP"},
		{name: "line comment with block start does not hide R31", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\t// /* note\n\tMOVD R31, R4\n", wantErr: "REGTMP"},
		{name: "semicolon second statement checked", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tCMP R3, R4; MOVD R31, R5\n", wantErr: "REGTMP"},
		{name: "R31 in plus-indexed form", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tMOVD (R3+R31), R4\n", wantErr: "REGTMP"},
		{name: "constant expression shift out of range", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "\tSLD $(32+32), R3, R4\n", wantErr: "[0, 63]"},
		{name: "macro-expanded R31 rejected", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "#define TMP R31\n\tMOVD TMP, R3\n", wantErr: "REGTMP"},
		{name: "macro-expanded unaligned DS-form disp", arch: asmgen_arch_ppc64.NewLittleEndian(), body: "#define OFF (4+2)\n\tMOVD OFF(R3), R4\n", wantErr: "multiple of 4"},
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

func TestValidatorAcceptsValidPPC64Bodies(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		arch *asmgen_arch_ppc64.PPC64Arch
		name string
		body string
	}{
		{name: "power8", arch: asmgen_arch_ppc64.NewLittleEndian(), body: `// comment
/* block comment mentioning R31 and R2 */
#define X 1
loop: CMP R4, R2
	PCALIGN $0x10
	MOVD $0, R0
	XOR R0, R0, R0
	OR $0, R0, R0
	MOVD 8(R3), R4
	MOVW R4, 2(R3)
	MOVDU 8(R3), R5
	MOVDBR (R3), R6
	MOVDBR (R3)(R0), R6
	CMP R4, $0
	TW $31, R3, R0
	ADD $8, R0, R3
	SUB $16, R1
	ADD $16, R1
	MOVD LR, R5
	VSPLTISB $-16, V1
	VSPLTISW $15, V1
	VSLDOI $15, V1, V2, V3
	VSPLTH $7, V1, V2
	XXSPLTW VS1, $3, VS2
	SLD $3, R4, R5
	SLW $3, R4, R5
	RLWNM $8, R4, $0x000000ff, R5
	RLWNM $0, R4, $0xffffffff, R5
	RLWMI $8, R4, $16, $23, R5
	XXLXOR F1, F1, F1
	LXVD2X (R3)(R0), V1
	XXPERMDI V1, V1, $2, V1
	VPERM V1, V2, V3, V4
	RET
`},
		{name: "power9", arch: asmgen_arch_ppc64.NewBigEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9)), body: `
	CMPEQB R3, R4, CR1
	SETB CR1, R5
	MADDLD R3, R4, R5, R6
	XXSPLTIB $255, VS1
	VCMPNEZB V1, V2, V3
	RET
`},
		{name: "power10", arch: asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10)), body: `
	MOVD 4(R3), R4
	MOVD 40002(R3), R4
	MOVD R4, -40002(R3)
	MOVW 40002(R3), R4
	XXBRD VS1, VS2
	VDIVSD V1, V2, V3
	LXV 16(R3), V1
	LXVX R3, R0, V2
	LXVP 16(R3), VS2
	BRD R4, R5
	CNTTZD R5, R6
	RET
`},
		{name: "shared address table", arch: asmgen_arch_ppc64.NewShared(), body: "DATA tbl<>+0(SB)/8, $\u00b7target(SB)\nDATA tbl<>+8(SB)/1, $0x1\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			require.NoError(t, testCase.arch.ValidateHandler(t.Context(), testCase.name, testCase.body))
		})
	}
}

func TestValidatorReportsParseFailuresOnce(t *testing.T) {
	t.Parallel()

	err := asmgen_arch_ppc64.NewLittleEndian().ValidateHandler(t.Context(), "include", "#include \"missing.h\"\n\tMOVD R31, R3\n")
	require.ErrorIs(t, err, asmgen.ErrHandlerValidation)
	assert.NotContains(t, err.Error(), "failed: asmgen: handler validation failed")
}

func TestValidatorStopsWhenCancelled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancelCause(t.Context())
	cause := errors.New("caller gave up")
	cancel(cause)
	err := asmgen_arch_ppc64.NewLittleEndian().ValidateHandler(ctx, "cancelled", "\tRET\n")
	require.ErrorIs(t, err, asmgen.ErrCancelled)
	require.ErrorIs(t, err, cause)
}

func TestValidatorCapsReportedProblems(t *testing.T) {
	t.Parallel()

	body := strings.Repeat("\tMOVD R31, R3\n", 150)
	err := asmgen_arch_ppc64.NewLittleEndian().ValidateHandler(t.Context(), "many", body)
	require.ErrorIs(t, err, asmgen.ErrHandlerValidation)
	assert.ErrorContains(t, err, "and 50 more problems")
}
