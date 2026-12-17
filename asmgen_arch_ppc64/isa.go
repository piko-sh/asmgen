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

package asmgen_arch_ppc64

import (
	"piko.sh/asmgen/asmppc64"
)

// ISALevel selects the minimum Power ISA generation assumed by helpers and validation.
type ISALevel uint8

const (
	// ISAPower8 targets Power ISA 2.07 (POWER8), the baseline Go ppc64 target.
	ISAPower8 ISALevel = iota

	// ISAPower9 targets Power ISA 3.0 (POWER9), enabling LXV, LXVX, CNTTZD, MODSD/MODUD and
	// VCTZLSBB/VCLZLSBB.
	ISAPower9

	// ISAPower10 targets Power ISA 3.1 (POWER10), enabling BRD/BRW/BRH, LXVP/STXVP, XXSPLTIW
	// and VMULLD.
	ISAPower10
)

var (
	// power9Mnemonics lists the Go ppc64 mnemonics that encode Power ISA 3.0 (POWER9)
	// instructions.
	power9Mnemonics = mnemonicSet(
		asmppc64.OperationModuloSigned64Bits,
		asmppc64.OperationModuloUnsigned64Bits,
		asmppc64.OperationModuloSigned32Bits,
		asmppc64.OperationModuloUnsigned32Bits,
		asmppc64.OperationCountTrailingZeros64Bits,
		asmppc64.OperationCountTrailingZeros32Bits,
		asmppc64.OperationCountTrailingZeros64BitsSetCondition,
		asmppc64.OperationCountTrailingZeros32BitsSetCondition,
		asmppc64.OperationAddExtendedAlternateCarry,
		asmppc64.OperationMultiplyAddLow64Bits,
		asmppc64.OperationMultiplyAddHighSigned64Bits,
		asmppc64.OperationMultiplyAddHighUnsigned64Bits,
		asmppc64.OperationSignExtend32BitsShiftLeftImmediate,
		asmppc64.OperationSignExtend32BitsShiftLeftImmediateSetCondition,
		asmppc64.OperationCompareEqualBytes,
		asmppc64.OperationSetBoolean,
		asmppc64.OperationDeliverRandomNumber,
		asmppc64.OperationVectorLoad,
		asmppc64.OperationVectorStore,
		asmppc64.OperationVectorLoadIndexed,
		asmppc64.OperationVectorStoreIndexed,
		asmppc64.OperationVectorLoadLeft,
		asmppc64.OperationVectorStoreLeft,
		asmppc64.OperationVectorLoadLeftJustifiedWithLength,
		asmppc64.OperationVectorStoreLeftJustifiedWithLength,
		asmppc64.OperationVectorLoadByte16X,
		asmppc64.OperationVectorStoreByte16X,
		asmppc64.OperationVectorLoadHalfword8X,
		asmppc64.OperationVectorStoreHalfword8X,
		asmppc64.OperationMoveToVectorScalarDoublewords,
		asmppc64.OperationMoveFromVectorScalarLowDoubleword,
		asmppc64.OperationMoveToVectorScalarWordSplat,
		asmppc64.OperationVectorScalarSplatImmediateByte,
		asmppc64.OperationVectorScalarPermute,
		asmppc64.OperationVectorScalarByteReverseQuadword,
		asmppc64.OperationVectorScalarByteReverseDoubleword,
		asmppc64.OperationVectorScalarByteReverseWord,
		asmppc64.OperationVectorScalarByteReverseHalfword,
		asmppc64.OperationVectorPermuteRight,
		asmppc64.OperationVectorBitPermuteDoubleword,
		asmppc64.OperationVectorCompareNotEqualByte,
		asmppc64.OperationVectorCompareNotEqualByteSetCR,
		asmppc64.OperationVectorCompareNotEqualHalfword,
		asmppc64.OperationVectorCompareNotEqualHalfwordSetCR,
		asmppc64.OperationVectorCompareNotEqualWord,
		asmppc64.OperationVectorCompareNotEqualWordSetCR,
		asmppc64.OperationVectorCompareNotEqualOrZeroByte,
		asmppc64.OperationVectorCompareNotEqualOrZeroByteSetCR,
		asmppc64.OperationVectorCountLeadingZeroLeastSignificantBitsByte,
		asmppc64.OperationVectorCountTrailingZeroLeastSignificantBitsByte,
		"COPY", "PASTECC", "XSMAXJDP", "XSMINJDP",
	)

	// power10Mnemonics lists the Go ppc64 mnemonics that encode Power ISA 3.1 (POWER10)
	// instructions, following the generated tables in Go's ppc64 assembler.
	power10Mnemonics = mnemonicSet(
		asmppc64.OperationByteReverse64Bits,
		asmppc64.OperationByteReverse32Bits,
		asmppc64.OperationByteReverse16Bits,
		asmppc64.OperationVectorLoadPair,
		asmppc64.OperationVectorStorePair,
		asmppc64.OperationVectorScalarSplatImmediateWord,
		asmppc64.OperationVectorMultiplyLowDoubleword,
		"CFUGED", "CNTLZDM", "CNTTZDM", "DCFFIXQQ", "DCTFIXQQ", "HASHCHK", "HASHCHKP",
		"HASHST", "HASHSTP", "LXVKQ", "LXVPX", "LXVRBX", "LXVRDX", "LXVRHX", "LXVRWX",
		"MTVSRBM", "MTVSRBMI", "MTVSRDM", "MTVSRHM", "MTVSRQM", "MTVSRWM", "PADDI", "PDEPD",
		"PEXTD", "PLBZ", "PLD", "PLFD", "PLFS", "PLHA", "PLHZ", "PLQ", "PLWA", "PLWZ",
		"PLXSD", "PLXSSP", "PLXV", "PLXVP", "PMXVBF16GER2", "PMXVBF16GER2NN",
		"PMXVBF16GER2NP", "PMXVBF16GER2PN", "PMXVBF16GER2PP", "PMXVF16GER2", "PMXVF16GER2NN",
		"PMXVF16GER2NP", "PMXVF16GER2PN", "PMXVF16GER2PP", "PMXVF32GER", "PMXVF32GERNN",
		"PMXVF32GERNP", "PMXVF32GERPN", "PMXVF32GERPP", "PMXVF64GER", "PMXVF64GERNN",
		"PMXVF64GERNP", "PMXVF64GERPN", "PMXVF64GERPP", "PMXVI16GER2", "PMXVI16GER2PP",
		"PMXVI16GER2S", "PMXVI16GER2SPP", "PMXVI4GER8", "PMXVI4GER8PP", "PMXVI8GER4",
		"PMXVI8GER4PP", "PMXVI8GER4SPP", "PNOP", "PSTB", "PSTD", "PSTFD", "PSTFS", "PSTH",
		"PSTQ", "PSTW", "PSTXSD", "PSTXSSP", "PSTXV", "PSTXVP", "SETBC", "SETBCR", "SETNBC",
		"SETNBCR", "STXVPX", "STXVRBX", "STXVRDX", "STXVRHX", "STXVRWX", "VCFUGED", "VCLRLB",
		"VCLRRB", "VCLZDM", "VCMPEQUQ", "VCMPEQUQCC", "VCMPGTSQ", "VCMPGTSQCC", "VCMPGTUQ",
		"VCMPGTUQCC", "VCMPSQ", "VCMPUQ", "VCNTMBB", "VCNTMBD", "VCNTMBH", "VCNTMBW",
		"VCTZDM", "VDIVESD", "VDIVESQ", "VDIVESW", "VDIVEUD", "VDIVEUQ", "VDIVEUW", "VDIVSD",
		"VDIVSQ", "VDIVSW", "VDIVUD", "VDIVUQ", "VDIVUW", "VEXPANDBM", "VEXPANDDM",
		"VEXPANDHM", "VEXPANDQM", "VEXPANDWM", "VEXTDDVLX", "VEXTDDVRX", "VEXTDUBVLX",
		"VEXTDUBVRX", "VEXTDUHVLX", "VEXTDUHVRX", "VEXTDUWVLX", "VEXTDUWVRX", "VEXTRACTBM",
		"VEXTRACTDM", "VEXTRACTHM", "VEXTRACTQM", "VEXTRACTWM", "VEXTSD2Q", "VGNB",
		"VINSBLX", "VINSBRX", "VINSBVLX", "VINSBVRX", "VINSD", "VINSDLX", "VINSDRX",
		"VINSHLX", "VINSHRX", "VINSHVLX", "VINSHVRX", "VINSW", "VINSWLX", "VINSWRX",
		"VINSWVLX", "VINSWVRX", "VMODSD", "VMODSQ", "VMODSW", "VMODUD", "VMODUQ", "VMODUW",
		"VMSUMCUD", "VMULESD", "VMULEUD", "VMULHSD", "VMULHSW", "VMULHUD", "VMULHUW",
		"VMULOSD", "VMULOUD", "VPDEPD", "VPEXTD", "VRLQ", "VRLQMI", "VRLQNM", "VSLDBI",
		"VSLQ", "VSRAQ", "VSRDBI", "VSRQ", "VSTRIBL", "VSTRIBLCC", "VSTRIBR", "VSTRIBRCC",
		"VSTRIHL", "VSTRIHLCC", "VSTRIHR", "VSTRIHRCC", "XSCMPEQQP", "XSCMPGEQP",
		"XSCMPGTQP", "XSCVQPSQZ", "XSCVQPUQZ", "XSCVSQQP", "XSCVUQQP", "XSMAXCQP",
		"XSMINCQP", "XVBF16GER2", "XVBF16GER2NN", "XVBF16GER2NP", "XVBF16GER2PN",
		"XVBF16GER2PP", "XVCVBF16SPN", "XVCVSPBF16", "XVF16GER2", "XVF16GER2NN",
		"XVF16GER2NP", "XVF16GER2PN", "XVF16GER2PP", "XVF32GER", "XVF32GERNN", "XVF32GERNP",
		"XVF32GERPN", "XVF32GERPP", "XVF64GER", "XVF64GERNN", "XVF64GERNP", "XVF64GERPN",
		"XVF64GERPP", "XVI16GER2", "XVI16GER2PP", "XVI16GER2S", "XVI16GER2SPP", "XVI4GER8",
		"XVI4GER8PP", "XVI8GER4", "XVI8GER4PP", "XVI8GER4SPP", "XVTLSBB", "XXBLENDVB",
		"XXBLENDVD", "XXBLENDVH", "XXBLENDVW", "XXEVAL", "XXGENPCVBM", "XXGENPCVDM",
		"XXGENPCVHM", "XXGENPCVWM", "XXMFACC", "XXMTACC", "XXPERMX", "XXSETACCZ",
		"XXSPLTI32DX", "XXSPLTIDP",
	)
)

// Valid reports whether the ISA level is a known Power ISA generation.
//
// Returns bool which is true for ISAPower8, ISAPower9 or ISAPower10.
func (l ISALevel) Valid() bool {
	return l <= ISAPower10
}

// String returns the GOPPC64 name for the ISA level.
//
// Returns string which is "power8", "power9", "power10" or "unknown".
func (l ISALevel) String() string {
	switch l {
	case ISAPower8:
		return "power8"
	case ISAPower9:
		return "power9"
	case ISAPower10:
		return "power10"
	default:
		return "unknown"
	}
}

// requiredISA returns the lowest Power ISA level that encodes mnemonic.
//
// Takes mnemonic (string) which is the Go ppc64 instruction name.
//
// Returns ISALevel which is ISAPower10, ISAPower9 or ISAPower8.
func requiredISA(mnemonic string) ISALevel {
	if _, found := power10Mnemonics[mnemonic]; found {
		return ISAPower10
	}
	if _, found := power9Mnemonics[mnemonic]; found {
		return ISAPower9
	}
	return ISAPower8
}

// mnemonicSet builds a set from a list of mnemonics.
//
// Takes mnemonics (...string) which are the set members.
//
// Returns map[string]struct{} which holds every mnemonic.
func mnemonicSet(mnemonics ...string) map[string]struct{} {
	set := make(map[string]struct{}, len(mnemonics))
	for _, mnemonic := range mnemonics {
		set[mnemonic] = struct{}{}
	}
	return set
}
