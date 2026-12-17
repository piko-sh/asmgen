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

package asmarm64

const (
	// DirectiveWord is the WORD pseudo-mnemonic: emit a literal 32-bit word into the
	// instruction stream. Used to encode NEON SIMD ops the Plan 9 assembler does not
	// recognise by mnemonic.
	DirectiveWord = "WORD"

	// DirectiveNoLocalPointers is the NO_LOCAL_POINTERS funcdata directive emitted at the
	// top of FRAMEd handlers that store no Go pointers in their frame, so the stack scanner
	// skips the frame.
	DirectiveNoLocalPointers = "NO_LOCAL_POINTERS"

	// OperationAdd is the ADD mnemonic: integer addition.
	OperationAdd = "ADD"

	// OperationArithmeticShiftRight shifts Rn right with sign extension into Rd. Use ASR Rm,
	// Rn, Rd for a register count or ASR $n, Rn, Rd for an immediate.
	OperationArithmeticShiftRight = "ASR"

	// OperationBitwiseAnd is the AND mnemonic: bitwise conjunction.
	OperationBitwiseAnd = "AND"

	// OperationBitwiseAndNot computes Rd = Rn &^ Rm in BIC Rm, Rn, Rd.
	OperationBitwiseAndNot = "BIC"

	// OperationBitwiseOr is the ORR mnemonic: bitwise inclusive OR.
	OperationBitwiseOr = "ORR"

	// OperationBranch is the B mnemonic: unconditional branch.
	OperationBranch = "B"

	// OperationBranchAndLink is the BL mnemonic: branch with link (function call).
	OperationBranchAndLink = "BL"

	// OperationBranchIfEqual is the BEQ mnemonic: branch if the equality flag is set.
	OperationBranchIfEqual = "BEQ"

	// OperationBranchIfGreaterOrEqualSigned is the BGE mnemonic: branch if the signed
	// comparison flagged greater-or-equal.
	OperationBranchIfGreaterOrEqualSigned = "BGE"

	// OperationBranchIfGreaterSigned is the BGT mnemonic: branch if the signed comparison
	// flagged greater-than.
	OperationBranchIfGreaterSigned = "BGT"

	// OperationBranchIfHigher is the BHI mnemonic: branch when unsigned strictly greater
	// (C=1 and Z=0).
	OperationBranchIfHigher = "BHI"

	// OperationBranchIfHigherOrSame is the BHS mnemonic: branch when unsigned
	// greater-or-equal (C=1). Synonym of BCS.
	OperationBranchIfHigherOrSame = "BHS"

	// OperationBranchIfLessOrEqualSigned is the BLE mnemonic: branch when the signed
	// less-than-or-equal flags are set.
	OperationBranchIfLessOrEqualSigned = "BLE"

	// OperationBranchIfLessSigned is the BLT mnemonic: branch if the signed comparison
	// flagged less-than.
	OperationBranchIfLessSigned = "BLT"

	// OperationBranchIfLower is the BLO mnemonic: branch when unsigned strictly less (C=0).
	// Synonym of BCC.
	OperationBranchIfLower = "BLO"

	// OperationBranchIfNotEqual is the BNE mnemonic: branch if the equality flag is clear.
	OperationBranchIfNotEqual = "BNE"

	// OperationCompare sets flags for Rn minus Rm in CMP Rm, Rn or Rn minus imm in CMP $imm,
	// Rn.
	OperationCompare = "CMP"

	// OperationCompareAndBranchIfNotZero is the CBNZ mnemonic: branch when the operand is
	// non-zero, without setting flags.
	OperationCompareAndBranchIfNotZero = "CBNZ"

	// OperationCompareAndBranchIfZero is the CBZ mnemonic: branch if the source register is
	// zero.
	OperationCompareAndBranchIfZero = "CBZ"

	// OperationConditionalSelect writes Rn to Rd when cond holds and Rm otherwise in CSEL
	// cond, Rn, Rm, Rd.
	OperationConditionalSelect = "CSEL"

	// OperationConditionalSet is the CSET mnemonic: write 1 or 0 to a destination register
	// based on a condition flag.
	OperationConditionalSet = "CSET"

	// OperationExclusiveOr is the EOR mnemonic: bitwise XOR.
	OperationExclusiveOr = "EOR"

	// OperationFloatAbsolute64Bits is the FABSD mnemonic: absolute value of a 64-bit float.
	OperationFloatAbsolute64Bits = "FABSD"

	// OperationFloatAddScalarDouble emits the ARM64 FADDD mnemonic (scalar 64-bit float
	// add).
	OperationFloatAddScalarDouble = "FADDD"

	// OperationFloatAddScalarSingle emits the ARM64 FADDS mnemonic (scalar 32-bit float
	// add).
	OperationFloatAddScalarSingle = "FADDS"

	// OperationFloatCompare64Bits compares Fn with Fm and sets the condition flags in FCMPD
	// Fm, Fn.
	OperationFloatCompare64Bits = "FCMPD"

	// OperationFloatConvertDoubleToSingle is the FCVTDS mnemonic.
	//
	// FCVTDS Fn, Fd rounds the 64-bit float in Fn to a 32-bit float in Fd in the current
	// rounding mode (round to nearest even under Go).
	OperationFloatConvertDoubleToSingle = "FCVTDS"

	// OperationFloatConvertSingleToDouble is the FCVTSD mnemonic.
	//
	// FCVTSD Fn, Fd widens the 32-bit float in Fn to a 64-bit float in Fd, which is exact.
	OperationFloatConvertSingleToDouble = "FCVTSD"

	// OperationFloatConvertToSignedInt64Bits is the FCVTZSD mnemonic: convert a 64-bit float
	// to a signed integer with round-toward-zero.
	OperationFloatConvertToSignedInt64Bits = "FCVTZSD"

	// OperationFloatConvertToUnsignedInt64Bits is the FCVTZUD mnemonic: convert a 64-bit
	// float to an unsigned integer with round-toward-zero.
	OperationFloatConvertToUnsignedInt64Bits = "FCVTZUD"

	// OperationFloatDivideScalarDouble computes Fd = Fn / Fm in FDIVD Fm, Fn, Fd.
	OperationFloatDivideScalarDouble = "FDIVD"

	// OperationFloatDivideScalarSingle computes Fd = Fn / Fm in FDIVS Fm, Fn, Fd.
	OperationFloatDivideScalarSingle = "FDIVS"

	// OperationFloatMove32Bits emits the ARM64 FMOVS mnemonic (move 32-bit float).
	OperationFloatMove32Bits = "FMOVS"

	// OperationFloatMove64Bits is the FMOVD mnemonic: move 8 bytes between memory and a
	// 64-bit floating-point register.
	OperationFloatMove64Bits = "FMOVD"

	// OperationFloatMultiplyAddScalarSingle computes Fd = Fa + Fn*Fm with one rounding in
	// FMADDS Fm, Fa, Fn, Fd.
	OperationFloatMultiplyAddScalarSingle = "FMADDS"

	// OperationFloatMultiplyScalarDouble emits the ARM64 FMULD mnemonic (scalar 64-bit float
	// multiply).
	OperationFloatMultiplyScalarDouble = "FMULD"

	// OperationFloatMultiplyScalarSingle emits the ARM64 FMULS mnemonic (scalar 32-bit float
	// multiply).
	OperationFloatMultiplyScalarSingle = "FMULS"

	// OperationFloatNegate64Bits is the FNEGD mnemonic: negate a 64-bit float.
	OperationFloatNegate64Bits = "FNEGD"

	// OperationFloatRoundToMinus64Bits is the FRINTMD mnemonic: round a 64-bit float toward
	// minus infinity (floor).
	OperationFloatRoundToMinus64Bits = "FRINTMD"

	// OperationFloatRoundToNearestAway64Bits is the FRINTAD mnemonic: round a 64-bit float
	// to nearest, ties away from zero.
	OperationFloatRoundToNearestAway64Bits = "FRINTAD"

	// OperationFloatRoundToPlus64Bits is the FRINTPD mnemonic: round a 64-bit float toward
	// plus infinity (ceil).
	OperationFloatRoundToPlus64Bits = "FRINTPD"

	// OperationFloatRoundToZero64Bits is the FRINTZD mnemonic: round a 64-bit float toward
	// zero (truncate).
	OperationFloatRoundToZero64Bits = "FRINTZD"

	// OperationFloatSquareRoot64Bits is the FSQRTD mnemonic.
	OperationFloatSquareRoot64Bits = "FSQRTD"

	// OperationFloatSquareRootScalarSingle emits the ARM64 FSQRTS mnemonic (scalar 32-bit
	// float square root).
	OperationFloatSquareRootScalarSingle = "FSQRTS"

	// OperationFloatSubtractScalarDouble computes Fd = Fn - Fm in FSUBD Fm, Fn, Fd.
	OperationFloatSubtractScalarDouble = "FSUBD"

	// OperationFloatSubtractScalarSingle computes Fd = Fn - Fm in FSUBS Fm, Fn, Fd.
	OperationFloatSubtractScalarSingle = "FSUBS"

	// OperationJump is the JMP pseudo-mnemonic.
	//
	// The Plan-9 arm64 assembler accepts JMP for unconditional branches to symbolic labels
	// (e.g. JMP dispatchExit(SB)) and lowers it to a B instruction.
	OperationJump = "JMP"

	// OperationLoadPair is the LDP mnemonic: load two registers from adjacent memory.
	OperationLoadPair = "LDP"

	// OperationLogicalShiftLeft shifts Rn left into Rd. Use LSL Rm, Rn, Rd for a register
	// count or LSL $n, Rn, Rd for an immediate.
	OperationLogicalShiftLeft = "LSL"

	// OperationLogicalShiftRight shifts Rn right with zero fill into Rd. Use LSR Rm, Rn, Rd
	// for a register count or LSR $n, Rn, Rd for an immediate.
	OperationLogicalShiftRight = "LSR"

	// OperationLogicalShiftRight32Bits shifts the low 32 bits of Rn right with zero fill
	// into Rd. Use LSRW Rm, Rn, Rd for a register count or LSRW $n, Rn, Rd for an immediate.
	OperationLogicalShiftRight32Bits = "LSRW"

	// OperationMove16Bits is the MOVH mnemonic: move 2 bytes (one halfword).
	OperationMove16Bits = "MOVH"

	// OperationMove16BitsUnsigned is the MOVHU mnemonic: zero-extending 16-bit (halfword)
	// load.
	OperationMove16BitsUnsigned = "MOVHU"

	// OperationMove32Bits is the MOVW mnemonic: signed 32-bit (word) move, sign-extending
	// into a 64-bit register.
	OperationMove32Bits = "MOVW"

	// OperationMove32BitsUnsigned is the MOVWU mnemonic: zero-extending 32-bit (word) load.
	OperationMove32BitsUnsigned = "MOVWU"

	// OperationMove64Bits is the MOVD mnemonic: move 8 bytes (one doubleword) between memory
	// and a 64-bit register.
	OperationMove64Bits = "MOVD"

	// OperationMove8Bits is the MOVB mnemonic: move a single byte.
	OperationMove8Bits = "MOVB"

	// OperationMove8BitsUnsigned is the MOVBU mnemonic: zero-extending 8-bit (byte) load.
	OperationMove8BitsUnsigned = "MOVBU"

	// OperationMoveNegated is the MVN mnemonic: bitwise NOT (move and invert).
	OperationMoveNegated = "MVN"

	// OperationMultiply is the MUL mnemonic: integer multiplication.
	OperationMultiply = "MUL"

	// OperationSignedMultiplyHigh is the SMULH mnemonic.
	OperationSignedMultiplyHigh = "SMULH"

	// OperationUnsignedMultiplyHigh is the UMULH mnemonic.
	OperationUnsignedMultiplyHigh = "UMULH"

	// OperationMultiplyAdd is the MADD mnemonic.
	//
	// MADD Rm, Ra, Rn, Rd sets Rd = Ra + Rn*Rm.
	OperationMultiplyAdd = "MADD"

	// OperationMultiplySubtract is the MSUB mnemonic.
	//
	// MSUB Rm, Ra, Rn, Rd sets Rd = Ra - Rn*Rm.
	OperationMultiplySubtract = "MSUB"

	// OperationCountLeadingZeros is the CLZ mnemonic.
	//
	// CLZ Rn, Rd sets Rd to the number of leading zero bits in Rn, giving 64 for zero.
	OperationCountLeadingZeros = "CLZ"

	// OperationReverseBits is the RBIT mnemonic.
	OperationReverseBits = "RBIT"

	// OperationReverseBytes is the REV mnemonic.
	OperationReverseBytes = "REV"

	// OperationRotateRight is the ROR mnemonic.
	//
	// ROR Rm, Rn, Rd rotates Rn right by Rm mod 64. ROR $n, Rn, Rd uses a constant count.
	OperationRotateRight = "ROR"

	// OperationConditionalSelectIncrement is the CSINC mnemonic.
	//
	// CSINC cond, Rn, Rm, Rd sets Rd = Rn when cond holds and Rm + 1 otherwise.
	OperationConditionalSelectIncrement = "CSINC"

	// OperationConditionalSelectNegate is the CSNEG mnemonic.
	//
	// CSNEG cond, Rn, Rm, Rd sets Rd = Rn when cond holds and -Rm otherwise.
	OperationConditionalSelectNegate = "CSNEG"

	// OperationFloatMultiplyAddScalarDouble is the FMADDD mnemonic.
	//
	// FMADDD Fm, Fa, Fn, Fd sets Fd = Fa + Fn*Fm with one rounding.
	OperationFloatMultiplyAddScalarDouble = "FMADDD"

	// OperationFloatMultiplySubtractScalarDouble is the FMSUBD mnemonic.
	//
	// FMSUBD Fm, Fa, Fn, Fd sets Fd = Fa - Fn*Fm with one rounding.
	OperationFloatMultiplySubtractScalarDouble = "FMSUBD"

	// OperationFloatNegatedMultiplySubtractScalarDouble is the FNMSUBD mnemonic.
	//
	// FNMSUBD Fm, Fa, Fn, Fd sets Fd = Fn*Fm - Fa with one rounding.
	OperationFloatNegatedMultiplySubtractScalarDouble = "FNMSUBD"

	// OperationFloatMinimumScalarDouble is the FMIND mnemonic.
	//
	// FMIND Fm, Fn, Fd sets Fd to the smaller of Fn and Fm. A NaN operand gives NaN and -0
	// orders below +0.
	OperationFloatMinimumScalarDouble = "FMIND"

	// OperationFloatMaximumScalarDouble is the FMAXD mnemonic.
	//
	// FMAXD Fm, Fn, Fd sets Fd to the larger of Fn and Fm. A NaN operand gives NaN and +0
	// orders above -0.
	OperationFloatMaximumScalarDouble = "FMAXD"

	// OperationFloatMinimumNumberScalarDouble is the FMINNMD mnemonic.
	//
	// FMINNMD follows FMIND but returns the other operand when only one operand is a quiet
	// NaN.
	OperationFloatMinimumNumberScalarDouble = "FMINNMD"

	// OperationFloatMaximumNumberScalarDouble is the FMAXNMD mnemonic.
	//
	// FMAXNMD follows FMAXD but returns the other operand when only one operand is a quiet
	// NaN.
	OperationFloatMaximumNumberScalarDouble = "FMAXNMD"

	// OperationNegate is the NEG mnemonic: two's complement negate.
	OperationNegate = "NEG"

	// OperationReturn is the RET mnemonic: return from a subroutine.
	OperationReturn = "RET"

	// OperationSignedDivide computes the signed quotient Rn / Rm in SDIV Rm, Rn, Rd. A zero
	// divisor gives zero.
	OperationSignedDivide = "SDIV"

	// OperationUnsignedDivide computes the unsigned quotient Rn / Rm in UDIV Rm, Rn, Rd. A
	// zero divisor gives zero.
	OperationUnsignedDivide = "UDIV"

	// OperationSignedIntConvertToFloat64Bits is the SCVTFD mnemonic: convert a signed
	// integer to a 64-bit float.
	OperationSignedIntConvertToFloat64Bits = "SCVTFD"

	// OperationSignedIntConvertToFloat32Bits is the SCVTFS mnemonic.
	//
	// SCVTFS converts a signed 64-bit integer to float32 with a single rounding.
	OperationSignedIntConvertToFloat32Bits = "SCVTFS"

	// OperationStorePair is the STP mnemonic: store two registers to adjacent memory.
	OperationStorePair = "STP"

	// OperationSubtract computes Rd = Rn - Rm in SUB Rm, Rn, Rd.
	OperationSubtract = "SUB"

	// OperationTestBitAndBranchIfNotZero is the TBNZ mnemonic: branch when the specified bit
	// of the source register is set.
	OperationTestBitAndBranchIfNotZero = "TBNZ"

	// OperationTestBitAndBranchIfZero is the TBZ mnemonic: branch when the specified bit of
	// the operand is zero.
	OperationTestBitAndBranchIfZero = "TBZ"

	// OperationUnsignedIntConvertToFloat64Bits is the UCVTFD mnemonic: convert an unsigned
	// integer to a 64-bit float.
	OperationUnsignedIntConvertToFloat64Bits = "UCVTFD"

	// OperationUnsignedIntConvertToFloat32Bits is the UCVTFS mnemonic.
	//
	// UCVTFS converts an unsigned 64-bit integer to float32 with a single rounding.
	OperationUnsignedIntConvertToFloat32Bits = "UCVTFS"

	// OperationVectorAbsolute is the VABS mnemonic.
	OperationVectorAbsolute = "VABS"

	// OperationVectorAdd is the VADD mnemonic.
	OperationVectorAdd = "VADD"

	// OperationVectorAddAcross is the VADDV mnemonic.
	OperationVectorAddAcross = "VADDV"

	// OperationVectorAddPairwise is the VADDP mnemonic.
	OperationVectorAddPairwise = "VADDP"

	// OperationVectorBitClear is the VBIC mnemonic.
	//
	// VBIC Vm, Vn, Vd sets Vd = Vn &^ Vm.
	OperationVectorBitClear = "VBIC"

	// OperationVectorBitwiseAnd is the VAND mnemonic.
	OperationVectorBitwiseAnd = "VAND"

	// OperationVectorBitwiseInsertIfFalse is the VBIF mnemonic.
	//
	// VBIF Vm, Vn, Vd copies each bit of Vn into Vd where the bit of Vm is clear, leaving Vd
	// unchanged where it is set.
	OperationVectorBitwiseInsertIfFalse = "VBIF"

	// OperationVectorBitwiseInsertIfTrue is the VBIT mnemonic.
	//
	// VBIT Vm, Vn, Vd copies each bit of Vn into Vd where the bit of Vm is set, leaving Vd
	// unchanged where it is clear.
	OperationVectorBitwiseInsertIfTrue = "VBIT"

	// OperationVectorBitwiseNot is the VNOT mnemonic.
	OperationVectorBitwiseNot = "VNOT"

	// OperationVectorBitwiseOr is the VORR mnemonic.
	OperationVectorBitwiseOr = "VORR"

	// OperationVectorBitwiseSelect is the VBSL mnemonic.
	//
	// VBSL Vm, Vn, Vd uses Vd as the mask and sets Vd = (Vd & Vn) | (^Vd & Vm).
	OperationVectorBitwiseSelect = "VBSL"

	// OperationVectorCompareEqual is the VCMEQ mnemonic.
	OperationVectorCompareEqual = "VCMEQ"

	// OperationVectorCompareSignedGreater is the VCMGT mnemonic.
	//
	// VCMGT Vm, Vn, Vd sets each Vd lane to all ones where Vn > Vm (signed), else zero.
	OperationVectorCompareSignedGreater = "VCMGT"

	// OperationVectorCompareSignedGreaterOrEqual is the VCMGE mnemonic.
	//
	// VCMGE Vm, Vn, Vd sets each Vd lane to all ones where Vn >= Vm (signed), else zero.
	OperationVectorCompareSignedGreaterOrEqual = "VCMGE"

	// OperationVectorCompareUnsignedHigher is the VCMHI mnemonic.
	//
	// VCMHI Vm, Vn, Vd sets each Vd lane to all ones where Vn > Vm (unsigned), else zero.
	OperationVectorCompareUnsignedHigher = "VCMHI"

	// OperationVectorCompareUnsignedHigherOrSame is the VCMHS mnemonic.
	//
	// VCMHS Vm, Vn, Vd sets each Vd lane to all ones where Vn >= Vm (unsigned), else zero.
	OperationVectorCompareUnsignedHigherOrSame = "VCMHS"

	// OperationVectorDuplicate is the VDUP mnemonic.
	OperationVectorDuplicate = "VDUP"

	// OperationVectorExclusiveOr emits the ARM64 NEON VEOR mnemonic (vector bitwise
	// exclusive-or).
	OperationVectorExclusiveOr = "VEOR"

	// OperationVectorExtract is the VEXT mnemonic.
	//
	// VEXT $k, Vm, Vn, Vd sets Vd to the 16 bytes starting at byte k of Vn followed by Vm,
	// so Vd = Vn[k:] then Vm[:k].
	OperationVectorExtract = "VEXT"

	// OperationVectorExtractNarrow is the VXTN mnemonic.
	OperationVectorExtractNarrow = "VXTN"

	// OperationVectorExtractNarrowUpper is the VXTN2 mnemonic.
	OperationVectorExtractNarrowUpper = "VXTN2"

	// OperationVectorFloatAbsolute is the VFABS mnemonic.
	OperationVectorFloatAbsolute = "VFABS"

	// OperationVectorFloatAdd is the VFADD mnemonic.
	OperationVectorFloatAdd = "VFADD"

	// OperationVectorFloatAddPairwise is the VFADDP mnemonic.
	OperationVectorFloatAddPairwise = "VFADDP"

	// OperationVectorFloatCompareEqual is the VFCMEQ mnemonic.
	OperationVectorFloatCompareEqual = "VFCMEQ"

	// OperationVectorFloatCompareGreater is the VFCMGT mnemonic.
	//
	// VFCMGT Vm, Vn, Vd sets each Vd lane to all ones where Vn > Vm, else zero.
	OperationVectorFloatCompareGreater = "VFCMGT"

	// OperationVectorFloatCompareGreaterOrEqual is the VFCMGE mnemonic.
	//
	// VFCMGE Vm, Vn, Vd sets each Vd lane to all ones where Vn >= Vm, else zero.
	OperationVectorFloatCompareGreaterOrEqual = "VFCMGE"

	// OperationVectorFloatConvertLong is the VFCVTL mnemonic.
	OperationVectorFloatConvertLong = "VFCVTL"

	// OperationVectorFloatConvertLongUpper is the VFCVTL2 mnemonic.
	OperationVectorFloatConvertLongUpper = "VFCVTL2"

	// OperationVectorFloatConvertNarrow is the VFCVTN mnemonic.
	OperationVectorFloatConvertNarrow = "VFCVTN"

	// OperationVectorFloatConvertNarrowUpper is the VFCVTN2 mnemonic.
	OperationVectorFloatConvertNarrowUpper = "VFCVTN2"

	// OperationVectorFloatConvertToSignedTowardsZero is the VFCVTZS mnemonic.
	OperationVectorFloatConvertToSignedTowardsZero = "VFCVTZS"

	// OperationVectorFloatConvertToUnsignedTowardsZero is the VFCVTZU mnemonic.
	OperationVectorFloatConvertToUnsignedTowardsZero = "VFCVTZU"

	// OperationVectorFloatDivide is the VFDIV mnemonic.
	//
	// VFDIV Vm, Vn, Vd sets Vd = Vn / Vm.
	OperationVectorFloatDivide = "VFDIV"

	// OperationVectorFloatMaximum is the VFMAX mnemonic.
	OperationVectorFloatMaximum = "VFMAX"

	// OperationVectorFloatMinimum is the VFMIN mnemonic.
	OperationVectorFloatMinimum = "VFMIN"

	// OperationVectorFloatMultiply is the VFMUL mnemonic.
	OperationVectorFloatMultiply = "VFMUL"

	// OperationVectorFloatNegate is the VFNEG mnemonic.
	OperationVectorFloatNegate = "VFNEG"

	// OperationVectorFloatSquareRoot is the VFSQRT mnemonic.
	OperationVectorFloatSquareRoot = "VFSQRT"

	// OperationVectorFloatSubtract is the VFSUB mnemonic.
	//
	// VFSUB Vm, Vn, Vd sets Vd = Vn - Vm.
	OperationVectorFloatSubtract = "VFSUB"

	// OperationVectorFusedMultiplyAdd emits the ARM64 NEON VFMLA mnemonic (vector fused
	// multiply-add).
	OperationVectorFusedMultiplyAdd = "VFMLA"

	// OperationVectorLoadPairs is the VLD2 mnemonic.
	OperationVectorLoadPairs = "VLD2"

	// OperationVectorLoadQuads is the VLD4 mnemonic.
	OperationVectorLoadQuads = "VLD4"

	// OperationVectorLoadSingle emits the ARM64 NEON VLD1 mnemonic (vector load 1-element
	// structure).
	OperationVectorLoadSingle = "VLD1"

	// OperationVectorLoadTriples is the VLD3 mnemonic.
	OperationVectorLoadTriples = "VLD3"

	// OperationVectorMove is the VMOV mnemonic.
	OperationVectorMove = "VMOV"

	// OperationVectorMoveImmediate is the VMOVI mnemonic.
	OperationVectorMoveImmediate = "VMOVI"

	// OperationVectorMultiply is the VMUL mnemonic.
	OperationVectorMultiply = "VMUL"

	// OperationVectorNegate is the VNEG mnemonic.
	OperationVectorNegate = "VNEG"

	// OperationVectorPopulationCount is the VCNT mnemonic.
	OperationVectorPopulationCount = "VCNT"

	// OperationVectorShiftLeftImmediate shifts each lane of Vn left by n bits into Vd using
	// VSHL $n, Vn, Vd.
	OperationVectorShiftLeftImmediate = "VSHL"

	// OperationVectorSignedConvertToFloat is the VSCVTF mnemonic.
	OperationVectorSignedConvertToFloat = "VSCVTF"

	// OperationVectorSignedExtendLong is the VSXTL mnemonic.
	OperationVectorSignedExtendLong = "VSXTL"

	// OperationVectorSignedExtendLongUpper is the VSXTL2 mnemonic.
	OperationVectorSignedExtendLongUpper = "VSXTL2"

	// OperationVectorSignedMaximum is the VSMAX mnemonic.
	OperationVectorSignedMaximum = "VSMAX"

	// OperationVectorSignedMaximumAcross is the VSMAXV mnemonic.
	OperationVectorSignedMaximumAcross = "VSMAXV"

	// OperationVectorSignedMinimum is the VSMIN mnemonic.
	OperationVectorSignedMinimum = "VSMIN"

	// OperationVectorSignedMinimumAcross is the VSMINV mnemonic.
	OperationVectorSignedMinimumAcross = "VSMINV"

	// OperationVectorSignedSaturatingExtractNarrow is the VSQXTN mnemonic.
	OperationVectorSignedSaturatingExtractNarrow = "VSQXTN"

	// OperationVectorSignedSaturatingExtractNarrowUpper is the VSQXTN2 mnemonic.
	OperationVectorSignedSaturatingExtractNarrowUpper = "VSQXTN2"

	// OperationVectorSignedShiftLeftRegister is the VSSHL mnemonic.
	//
	// VSSHL Vm, Vn, Vd shifts each Vn lane left by the signed count in the matching Vm lane
	// (a negative count shifts right).
	OperationVectorSignedShiftLeftRegister = "VSSHL"

	// OperationVectorSignedShiftRightImmediate shifts each lane of Vn right arithmetically
	// by n bits into Vd using VSSHR $n, Vn, Vd.
	OperationVectorSignedShiftRightImmediate = "VSSHR"

	// OperationVectorSignedToUnsignedSaturatingExtractNarrow is the VSQXTUN mnemonic.
	OperationVectorSignedToUnsignedSaturatingExtractNarrow = "VSQXTUN"

	// OperationVectorSignedToUnsignedSaturatingExtractNarrowUpper is the VSQXTUN2 mnemonic.
	OperationVectorSignedToUnsignedSaturatingExtractNarrowUpper = "VSQXTUN2"

	// OperationVectorStorePairs is the VST2 mnemonic.
	OperationVectorStorePairs = "VST2"

	// OperationVectorStoreQuads is the VST4 mnemonic.
	OperationVectorStoreQuads = "VST4"

	// OperationVectorStoreSingle emits the ARM64 NEON VST1 mnemonic (vector store 1-element
	// structure).
	OperationVectorStoreSingle = "VST1"

	// OperationVectorStoreTriples is the VST3 mnemonic.
	OperationVectorStoreTriples = "VST3"

	// OperationVectorSubtract is the VSUB mnemonic.
	//
	// VSUB Vm, Vn, Vd sets Vd = Vn - Vm.
	OperationVectorSubtract = "VSUB"

	// OperationVectorTableLookup uses byte indices in Vm to select table entries for Vd.
	// VTBL writes zero for an out-of-range index.
	OperationVectorTableLookup = "VTBL"

	// OperationVectorTableLookupExtension uses byte indices in Vm to select table entries
	// for Vd. VTBX preserves the previous destination byte for an out-of-range index.
	OperationVectorTableLookupExtension = "VTBX"

	// OperationVectorTransposeEven is the VTRN1 mnemonic.
	OperationVectorTransposeEven = "VTRN1"

	// OperationVectorTransposeOdd is the VTRN2 mnemonic.
	OperationVectorTransposeOdd = "VTRN2"

	// OperationVectorUnsignedAddLongAcross is the VUADDLV mnemonic.
	OperationVectorUnsignedAddLongAcross = "VUADDLV"

	// OperationVectorUnsignedConvertToFloat is the VUCVTF mnemonic.
	OperationVectorUnsignedConvertToFloat = "VUCVTF"

	// OperationVectorUnsignedExtendLong is the VUXTL mnemonic.
	OperationVectorUnsignedExtendLong = "VUXTL"

	// OperationVectorUnsignedExtendLongUpper is the VUXTL2 mnemonic.
	OperationVectorUnsignedExtendLongUpper = "VUXTL2"

	// OperationVectorUnsignedMaximum is the VUMAX mnemonic.
	OperationVectorUnsignedMaximum = "VUMAX"

	// OperationVectorUnsignedMaximumAcross is the VUMAXV mnemonic.
	OperationVectorUnsignedMaximumAcross = "VUMAXV"

	// OperationVectorUnsignedMinimum is the VUMIN mnemonic.
	OperationVectorUnsignedMinimum = "VUMIN"

	// OperationVectorUnsignedMinimumAcross is the VUMINV mnemonic.
	OperationVectorUnsignedMinimumAcross = "VUMINV"

	// OperationVectorUnsignedSaturatingExtractNarrow is the VUQXTN mnemonic.
	OperationVectorUnsignedSaturatingExtractNarrow = "VUQXTN"

	// OperationVectorUnsignedSaturatingExtractNarrowUpper is the VUQXTN2 mnemonic.
	OperationVectorUnsignedSaturatingExtractNarrowUpper = "VUQXTN2"

	// OperationVectorUnsignedShiftLeftRegister is the VUSHL mnemonic.
	//
	// VUSHL Vm, Vn, Vd shifts each Vn lane left by the signed count in the matching Vm lane
	// (a negative count shifts right).
	OperationVectorUnsignedShiftLeftRegister = "VUSHL"

	// OperationVectorUnsignedShiftRightImmediate shifts each lane of Vn right logically by n
	// bits into Vd using VUSHR $n, Vn, Vd.
	OperationVectorUnsignedShiftRightImmediate = "VUSHR"

	// OperationVectorUnzipEven is the VUZP1 mnemonic.
	OperationVectorUnzipEven = "VUZP1"

	// OperationVectorUnzipOdd is the VUZP2 mnemonic.
	OperationVectorUnzipOdd = "VUZP2"

	// OperationVectorZipHigh is the VZIP2 mnemonic.
	OperationVectorZipHigh = "VZIP2"

	// OperationVectorZipLow is the VZIP1 mnemonic.
	OperationVectorZipLow = "VZIP1"
)
