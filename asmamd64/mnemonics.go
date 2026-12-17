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

package asmamd64

const (
	// OperationCompareStringByte is the CMPSB string-instruction that compares the bytes at
	// SI and DI and advances both pointers.
	OperationCompareStringByte = "CMPSB"

	// OperationMoveStringQuad is the MOVSQ string-instruction that copies 8 bytes from SI to
	// DI and advances both pointers.
	OperationMoveStringQuad = "MOVSQ"

	// DirectiveNoLocalPointers is the NO_LOCAL_POINTERS funcdata directive that tells the GC
	// stack walker the frame holds no Go pointers.
	DirectiveNoLocalPointers = "NO_LOCAL_POINTERS"

	// OperationRepeatStringPrefix is the REP prefix that repeats the following
	// string-instruction (CMPSB / MOVSB / MOVSQ) CX times.
	OperationRepeatStringPrefix = "REP"

	// OperationRepeatStringPrefixInline is the inline "REP;" prefix.
	OperationRepeatStringPrefixInline = "REP;"

	// OperationAbsolutePackedBytes is the PABSB mnemonic.
	OperationAbsolutePackedBytes = "PABSB"

	// OperationAbsolutePackedDoublewords is the PABSD mnemonic.
	OperationAbsolutePackedDoublewords = "PABSD"

	// OperationAbsolutePackedWords is the PABSW mnemonic.
	OperationAbsolutePackedWords = "PABSW"

	// OperationAdd64Bits is the ADDQ mnemonic: 64-bit signed/unsigned add.
	OperationAdd64Bits = "ADDQ"

	// OperationAddPackedBytes is the PADDB mnemonic.
	OperationAddPackedBytes = "PADDB"

	// OperationAddPackedDoubles is the ADDPD mnemonic: SSE add of two packed 64-bit floats.
	OperationAddPackedDoubles = "ADDPD"

	// OperationAddPackedDoublewords is the PADDL mnemonic.
	OperationAddPackedDoublewords = "PADDL"

	// OperationAddPackedQuadwords is the PADDQ mnemonic.
	OperationAddPackedQuadwords = "PADDQ"

	// OperationAddPackedSingles is the ADDPS mnemonic: SSE add of four packed 32-bit floats.
	OperationAddPackedSingles = "ADDPS"

	// OperationAddPackedWords is the PADDW mnemonic.
	OperationAddPackedWords = "PADDW"

	// OperationAddScalarDouble is the ADDSD mnemonic: add two 64-bit floats in the low lane
	// of an XMM pair.
	OperationAddScalarDouble = "ADDSD"

	// OperationAddScalarSingle is the ADDSS mnemonic: SSE scalar 32-bit float add.
	OperationAddScalarSingle = "ADDSS"

	// OperationAddUnsignedSaturatePackedBytes is the PADDUSB mnemonic.
	OperationAddUnsignedSaturatePackedBytes = "PADDUSB"

	// OperationAdjustStackPointer is the ADJSP pseudo-mnemonic used to frame abi0 CALLs out
	// of NOSPLIT|NOFRAME handlers.
	OperationAdjustStackPointer = "ADJSP"

	// OperationBitTestAndReset64Bits is the BTRQ mnemonic: test bit N of the operand, copy
	// it to CF, then clear it.
	OperationBitTestAndReset64Bits = "BTRQ"

	// OperationBitwiseAnd32Bits is the ANDL mnemonic: 32-bit bitwise AND.
	OperationBitwiseAnd32Bits = "ANDL"

	// OperationBitwiseAnd64Bits is the ANDQ mnemonic: 64-bit bitwise AND.
	OperationBitwiseAnd64Bits = "ANDQ"

	// OperationBitwiseAnd8Bits is the ANDB mnemonic: 8-bit bitwise AND.
	OperationBitwiseAnd8Bits = "ANDB"

	// OperationBitwiseAndNotPacked is the PANDN mnemonic.
	//
	// PANDN X1, X0 sets X0 = ^X0 & X1.
	OperationBitwiseAndNotPacked = "PANDN"

	// OperationBitwiseAndNotPackedDoubles is the ANDNPD mnemonic.
	//
	// ANDNPD X1, X0 sets X0 = ^X0 & X1.
	OperationBitwiseAndNotPackedDoubles = "ANDNPD"

	// OperationBitwiseAndNotPackedSingles is the ANDNPS mnemonic.
	//
	// ANDNPS X1, X0 sets X0 = ^X0 & X1.
	OperationBitwiseAndNotPackedSingles = "ANDNPS"

	// OperationBitwiseAndPacked is the PAND mnemonic.
	OperationBitwiseAndPacked = "PAND"

	// OperationBitwiseAndPackedDoubles is the ANDPD mnemonic.
	OperationBitwiseAndPackedDoubles = "ANDPD"

	// OperationBitwiseAndPackedSingles is the ANDPS mnemonic.
	OperationBitwiseAndPackedSingles = "ANDPS"

	// OperationBitwiseNot64Bits is the NOTQ mnemonic: 64-bit one's complement.
	OperationBitwiseNot64Bits = "NOTQ"

	// OperationBitwiseOr64Bits is the ORQ mnemonic: 64-bit bitwise OR.
	OperationBitwiseOr64Bits = "ORQ"

	// OperationBitwiseOr8Bits is the ORB mnemonic: 8-bit bitwise OR.
	OperationBitwiseOr8Bits = "ORB"

	// OperationBitwiseOrPacked is the POR mnemonic.
	OperationBitwiseOrPacked = "POR"

	// OperationBitwiseOrPackedDoubles is the ORPD mnemonic.
	OperationBitwiseOrPackedDoubles = "ORPD"

	// OperationBitwiseOrPackedSingles is the ORPS mnemonic.
	OperationBitwiseOrPackedSingles = "ORPS"

	// OperationBitwiseXor64Bits is the XORQ mnemonic: 64-bit bitwise XOR.
	OperationBitwiseXor64Bits = "XORQ"

	// OperationBitwiseXorPacked is the PXOR mnemonic.
	OperationBitwiseXorPacked = "PXOR"

	// OperationBlendVariablePackedBytes selects each byte from X1 when the corresponding
	// sign bit in X0 is set and keeps X2 otherwise. The mask register in PBLENDVB X0, X1, X2
	// must be X0.
	OperationBlendVariablePackedBytes = "PBLENDVB"

	// OperationBlendVariablePackedDoubles selects each 64-bit lane from X1 when the
	// corresponding sign bit in X0 is set and keeps X2 otherwise. The mask register in
	// BLENDVPD X0, X1, X2 must be X0.
	OperationBlendVariablePackedDoubles = "BLENDVPD"

	// OperationBlendVariablePackedSingles selects each 32-bit lane from X1 when the
	// corresponding sign bit in X0 is set and keeps X2 otherwise. The mask register in
	// BLENDVPS X0, X1, X2 must be X0.
	OperationBlendVariablePackedSingles = "BLENDVPS"

	// OperationCPUIdentification queries CPU identification and feature flags using EAX and
	// ECX. CPUID writes the results to EAX, EBX, ECX and EDX.
	OperationCPUIdentification = "CPUID"

	// OperationCall is the CALL mnemonic: push the return PC and branch to a subroutine.
	OperationCall = "CALL"

	// OperationCompare32Bits sets flags for the 32-bit difference src1 - src2 in CMPL src1,
	// src2.
	OperationCompare32Bits = "CMPL"

	// OperationCompare64Bits sets flags for the 64-bit difference src1 - src2 in CMPQ src1,
	// src2.
	OperationCompare64Bits = "CMPQ"

	// OperationCompare8Bits sets flags for the 8-bit difference src1 - src2 in CMPB src1,
	// src2.
	OperationCompare8Bits = "CMPB"

	// OperationCompareEqualPackedBytes is the PCMPEQB mnemonic.
	OperationCompareEqualPackedBytes = "PCMPEQB"

	// OperationCompareEqualPackedDoublewords is the PCMPEQL mnemonic.
	OperationCompareEqualPackedDoublewords = "PCMPEQL"

	// OperationCompareEqualPackedQuadwords is the PCMPEQQ mnemonic.
	OperationCompareEqualPackedQuadwords = "PCMPEQQ"

	// OperationCompareEqualPackedWords is the PCMPEQW mnemonic.
	OperationCompareEqualPackedWords = "PCMPEQW"

	// OperationCompareGreaterSignedPackedBytes is the PCMPGTB mnemonic.
	//
	// PCMPGTB X1, X0 sets each X0 lane to all ones where X0 > X1 (signed), else zero.
	OperationCompareGreaterSignedPackedBytes = "PCMPGTB"

	// OperationCompareGreaterSignedPackedDoublewords is the PCMPGTL mnemonic.
	//
	// PCMPGTL X1, X0 sets each X0 lane to all ones where X0 > X1 (signed), else zero.
	OperationCompareGreaterSignedPackedDoublewords = "PCMPGTL"

	// OperationCompareGreaterSignedPackedQuadwords is the PCMPGTQ mnemonic.
	//
	// PCMPGTQ X1, X0 sets each X0 lane to all ones where X0 > X1 (signed), else zero.
	OperationCompareGreaterSignedPackedQuadwords = "PCMPGTQ"

	// OperationCompareGreaterSignedPackedWords is the PCMPGTW mnemonic.
	//
	// PCMPGTW X1, X0 sets each X0 lane to all ones where X0 > X1 (signed), else zero.
	OperationCompareGreaterSignedPackedWords = "PCMPGTW"

	// OperationComparePackedDoubles is the CMPPD mnemonic.
	//
	// CMPPD X1, X0, $p sets each X0 lane to all ones where X0 <p> X1 holds, else zero. The
	// predicate p is 0 EQ, 1 LT, 2 LE, 3 UNORD, 4 NEQ, 5 NLT, 6 NLE, 7 ORD.
	OperationComparePackedDoubles = "CMPPD"

	// OperationComparePackedSingles is the CMPPS mnemonic.
	//
	// CMPPS X1, X0, $p sets each X0 lane to all ones where X0 <p> X1 holds, else zero. The
	// predicate p is 0 EQ, 1 LT, 2 LE, 3 UNORD, 4 NEQ, 5 NLT, 6 NLE, 7 ORD.
	OperationComparePackedSingles = "CMPPS"

	// OperationConditionalMove64BitsIfCarryClear is the CMOVQCC mnemonic: move 8 bytes only
	// when the carry flag is clear.
	OperationConditionalMove64BitsIfCarryClear = "CMOVQCC"

	// OperationConditionalMove64BitsIfEqual is the CMOVQEQ mnemonic.
	OperationConditionalMove64BitsIfEqual = "CMOVQEQ"

	// OperationConditionalMove64BitsIfNotEqual is the CMOVQNE mnemonic: move 8 bytes only
	// when the zero flag is clear.
	OperationConditionalMove64BitsIfNotEqual = "CMOVQNE"

	// OperationConvertPackedDoublesToSingles is the CVTPD2PS mnemonic.
	OperationConvertPackedDoublesToSingles = "CVTPD2PS"

	// OperationConvertPackedDoublewordsToDoubles is the CVTPL2PD mnemonic.
	OperationConvertPackedDoublewordsToDoubles = "CVTPL2PD"

	// OperationConvertPackedDoublewordsToSingles is the CVTPL2PS mnemonic.
	OperationConvertPackedDoublewordsToSingles = "CVTPL2PS"

	// OperationConvertPackedSinglesToDoubles is the CVTPS2PD mnemonic.
	OperationConvertPackedSinglesToDoubles = "CVTPS2PD"

	// OperationConvertQuadToOctword is the CQO mnemonic: sign-extend RAX into RDX:RAX, used
	// to prepare a dividend for IDIVQ.
	OperationConvertQuadToOctword = "CQO"

	// OperationConvertScalarDoubleToSingle is the CVTSD2SS mnemonic.
	//
	// CVTSD2SS rounds the low float64 lane to float32 in the current rounding mode and
	// leaves the upper destination lanes unchanged.
	OperationConvertScalarDoubleToSingle = "CVTSD2SS"

	// OperationConvertScalarSingleToDouble is the CVTSS2SD mnemonic.
	OperationConvertScalarSingleToDouble = "CVTSS2SD"

	// OperationConvertSignedQuadToScalarDouble is the CVTSQ2SD mnemonic: convert a 64-bit
	// signed integer to a scalar 64-bit float.
	OperationConvertSignedQuadToScalarDouble = "CVTSQ2SD"

	// OperationConvertSignedQuadToScalarSingle is the CVTSQ2SS mnemonic.
	//
	// CVTSQ2SS converts a signed 64-bit integer to float32 with a single rounding.
	OperationConvertSignedQuadToScalarSingle = "CVTSQ2SS"

	// OperationConvertTruncatePackedDoublesToDoublewords is the CVTTPD2PL mnemonic.
	OperationConvertTruncatePackedDoublesToDoublewords = "CVTTPD2PL"

	// OperationConvertTruncatePackedSinglesToDoublewords is the CVTTPS2PL mnemonic.
	OperationConvertTruncatePackedSinglesToDoublewords = "CVTTPS2PL"

	// OperationConvertTruncatedScalarDoubleToSignedQuad is the CVTTSD2SQ mnemonic: convert a
	// scalar 64-bit float to a 64-bit signed integer with round-toward-zero (truncation).
	OperationConvertTruncatedScalarDoubleToSignedQuad = "CVTTSD2SQ"

	// OperationDecrement64Bits is the DECQ mnemonic: 64-bit in-place subtract of 1.
	OperationDecrement64Bits = "DECQ"

	// OperationDividePackedDoubles is the DIVPD mnemonic.
	//
	// DIVPD X1, X0 sets X0 = X0 / X1.
	OperationDividePackedDoubles = "DIVPD"

	// OperationDividePackedSingles is the DIVPS mnemonic.
	//
	// DIVPS X1, X0 sets X0 = X0 / X1.
	OperationDividePackedSingles = "DIVPS"

	// OperationDivideScalarDouble sets the low lane of X0 to X0 / X1 in DIVSD X1, X0.
	OperationDivideScalarDouble = "DIVSD"

	// OperationDivideScalarSingle sets the low lane of X0 to X0 / X1 in DIVSS X1, X0.
	OperationDivideScalarSingle = "DIVSS"

	// OperationEvexBitwiseXorPackedDoublewords computes the bitwise XOR of packed 32-bit
	// integers with AVX-512.
	OperationEvexBitwiseXorPackedDoublewords = "VPXORD"

	// OperationEvexCompareUnsignedPackedDoublewords compares unsigned 32-bit lanes of Z2
	// against Z1. VPCMPUD $p, Z1, Z2, K1 sets the corresponding bit in K1 when predicate p
	// holds.
	OperationEvexCompareUnsignedPackedDoublewords = "VPCMPUD"

	// OperationExtendedGetControlRegister reads the extended control register selected by
	// ECX into EDX:EAX.
	OperationExtendedGetControlRegister = "XGETBV"

	// OperationIncrement64Bits is the INCQ mnemonic: 64-bit in-place add of 1.
	OperationIncrement64Bits = "INCQ"

	// OperationJump is the JMP mnemonic: unconditional branch.
	OperationJump = "JMP"

	// OperationJumpIfAbove is the JA mnemonic: jump when CF=0 and ZF=0, i.e. unsigned
	// greater-than.
	OperationJumpIfAbove = "JA"

	// OperationJumpIfAboveOrEqual is the JAE mnemonic: jump when the carry flag is clear,
	// i.e. unsigned greater-or-equal.
	OperationJumpIfAboveOrEqual = "JAE"

	// OperationJumpIfBelow is the JB mnemonic: jump when the carry flag is set, i.e.
	// unsigned less-than.
	OperationJumpIfBelow = "JB"

	// OperationJumpIfEqual is the JE mnemonic: branch if equal (alias of JZ).
	OperationJumpIfEqual = "JE"

	// OperationJumpIfGreaterOrEqualSigned is the JGE mnemonic.
	OperationJumpIfGreaterOrEqualSigned = "JGE"

	// OperationJumpIfGreaterSigned is the JG mnemonic: branch if signed greater.
	OperationJumpIfGreaterSigned = "JG"

	// OperationJumpIfGreaterSignedAlt is the JGT mnemonic, Plan 9's alternate spelling of JG
	// (signed strictly greater). Both forms are accepted by the assembler; the live codebase
	// uses both, so they map to separate consts to preserve byte-identical generator output.
	OperationJumpIfGreaterSignedAlt = "JGT"

	// OperationJumpIfLessOrEqualSigned is the JLE mnemonic.
	OperationJumpIfLessOrEqualSigned = "JLE"

	// OperationJumpIfLessSigned is the JL mnemonic: branch if signed less.
	OperationJumpIfLessSigned = "JL"

	// OperationJumpIfLessSignedAlt names JLT, the alternative spelling of JL for signed
	// less-than branches.
	OperationJumpIfLessSignedAlt = "JLT"

	// OperationJumpIfNotEqual is the JNE mnemonic: branch if not equal (alias of JNZ).
	OperationJumpIfNotEqual = "JNE"

	// OperationJumpIfNotZero is the JNZ mnemonic: branch if the zero flag is clear (alias of
	// JNE).
	OperationJumpIfNotZero = "JNZ"

	// OperationJumpIfSign is the JS mnemonic: jump when the sign flag is set (result
	// negative).
	OperationJumpIfSign = "JS"

	// OperationJumpIfZero is the JZ mnemonic: branch if the zero flag is set (alias of JE).
	OperationJumpIfZero = "JZ"

	// OperationLoadEffectiveAddress64Bits is the LEAQ mnemonic: compute an effective address
	// and store it in a 64-bit register.
	OperationLoadEffectiveAddress64Bits = "LEAQ"

	// OperationMaximumPackedDoubles is the MAXPD mnemonic.
	//
	// MAXPD X1, X0 sets each X0 lane to the larger of X0 and X1, returning X1 when either is
	// NaN or both are zero.
	OperationMaximumPackedDoubles = "MAXPD"

	// OperationMaximumPackedSingles is the MAXPS mnemonic.
	//
	// MAXPS X1, X0 sets each X0 lane to the larger of X0 and X1, returning X1 when either is
	// NaN or both are zero.
	OperationMaximumPackedSingles = "MAXPS"

	// OperationMaximumScalarDouble is the MAXSD mnemonic.
	//
	// MAXSD X1, X0 sets the low lane of X0 to the larger of X0 and X1. When either is NaN or
	// both are zero, it uses X1. The upper lane of X0 is unchanged.
	OperationMaximumScalarDouble = "MAXSD"

	// OperationMaximumScalarSingle is the MAXSS mnemonic.
	//
	// MAXSS is the float32 form of MAXSD, with the same NaN and signed-zero rules.
	OperationMaximumScalarSingle = "MAXSS"

	// OperationMaximumSignedPackedBytes is the PMAXSB mnemonic.
	OperationMaximumSignedPackedBytes = "PMAXSB"

	// OperationMaximumSignedPackedDoublewords is the PMAXSD mnemonic.
	OperationMaximumSignedPackedDoublewords = "PMAXSD"

	// OperationMaximumSignedPackedWords is the PMAXSW mnemonic.
	OperationMaximumSignedPackedWords = "PMAXSW"

	// OperationMaximumUnsignedPackedBytes is the PMAXUB mnemonic.
	OperationMaximumUnsignedPackedBytes = "PMAXUB"

	// OperationMaximumUnsignedPackedDoublewords is the PMAXUD mnemonic.
	OperationMaximumUnsignedPackedDoublewords = "PMAXUD"

	// OperationMaximumUnsignedPackedWords is the PMAXUW mnemonic.
	OperationMaximumUnsignedPackedWords = "PMAXUW"

	// OperationMinimumPackedDoubles is the MINPD mnemonic.
	//
	// MINPD X1, X0 sets each X0 lane to the smaller of X0 and X1, returning X1 when either
	// is NaN or both are zero.
	OperationMinimumPackedDoubles = "MINPD"

	// OperationMinimumPackedSingles is the MINPS mnemonic.
	//
	// MINPS X1, X0 sets each X0 lane to the smaller of X0 and X1, returning X1 when either
	// is NaN or both are zero.
	OperationMinimumPackedSingles = "MINPS"

	// OperationMinimumScalarDouble is the MINSD mnemonic.
	//
	// MINSD X1, X0 sets the low lane of X0 to the smaller of X0 and X1. When either is NaN
	// or both are zero, it uses X1. The upper lane of X0 is unchanged.
	OperationMinimumScalarDouble = "MINSD"

	// OperationMinimumScalarSingle is the MINSS mnemonic.
	//
	// MINSS is the float32 form of MINSD, with the same NaN and signed-zero rules.
	OperationMinimumScalarSingle = "MINSS"

	// OperationMinimumSignedPackedBytes is the PMINSB mnemonic.
	OperationMinimumSignedPackedBytes = "PMINSB"

	// OperationMinimumSignedPackedDoublewords is the PMINSD mnemonic.
	OperationMinimumSignedPackedDoublewords = "PMINSD"

	// OperationMinimumSignedPackedWords is the PMINSW mnemonic.
	OperationMinimumSignedPackedWords = "PMINSW"

	// OperationMinimumUnsignedPackedBytes is the PMINUB mnemonic.
	OperationMinimumUnsignedPackedBytes = "PMINUB"

	// OperationMinimumUnsignedPackedDoublewords is the PMINUD mnemonic.
	OperationMinimumUnsignedPackedDoublewords = "PMINUD"

	// OperationMinimumUnsignedPackedWords is the PMINUW mnemonic.
	OperationMinimumUnsignedPackedWords = "PMINUW"

	// OperationMove16To32BitsZeroExtended is the MOVWLZX mnemonic: move a 16-bit word into a
	// 32-bit register, zero-extending.
	OperationMove16To32BitsZeroExtended = "MOVWLZX"

	// OperationMove32To64BitsZeroExtended is the MOVLQZX mnemonic: move a 32-bit value into
	// a 64-bit register with zero extension.
	OperationMove32To64BitsZeroExtended = "MOVLQZX"

	// OperationMove32To64BitsSignExtended is the MOVLQSX mnemonic.
	OperationMove32To64BitsSignExtended = "MOVLQSX"

	// OperationMove16To64BitsSignExtended is the MOVWQSX mnemonic: load 2 bytes into a
	// 64-bit register, sign-extending the upper 48 bits.
	OperationMove16To64BitsSignExtended = "MOVWQSX"

	// OperationMove16To64BitsZeroExtended is the MOVWQZX mnemonic.
	OperationMove16To64BitsZeroExtended = "MOVWQZX"

	// OperationMove16Bits is the MOVW mnemonic: move 2 bytes (one word).
	OperationMove16Bits = "MOVW"

	// OperationMove32Bits is the MOVL mnemonic: move 4 bytes (one long).
	OperationMove32Bits = "MOVL"

	// OperationMove64Bits is the MOVQ mnemonic: move 8 bytes (one quad) between memory and a
	// 64-bit register.
	OperationMove64Bits = "MOVQ"

	// OperationMove8Bits is the MOVB mnemonic: move 1 byte.
	OperationMove8Bits = "MOVB"

	// OperationMove8To32BitsZeroExtended is the MOVBLZX mnemonic: move 1 byte into a 32-bit
	// register, zero-extending.
	OperationMove8To32BitsZeroExtended = "MOVBLZX"

	// OperationMove8To64BitsSignExtended is the MOVBQSX mnemonic.
	OperationMove8To64BitsSignExtended = "MOVBQSX"

	// OperationMove8To64BitsZeroExtended is the MOVBQZX mnemonic: load 1 byte into a 64-bit
	// register, zero-extending the upper 56 bits.
	OperationMove8To64BitsZeroExtended = "MOVBQZX"

	// OperationMoveAlignedPackedDoubles is the MOVAPD mnemonic: move two packed 64-bit
	// floats between aligned memory and an XMM register.
	OperationMoveAlignedPackedDoubles = "MOVAPD"

	// OperationMoveAlignedPackedSingles is the MOVAPS mnemonic: move four packed 32-bit
	// floats between aligned memory and an XMM register.
	OperationMoveAlignedPackedSingles = "MOVAPS"

	// OperationMoveMaskPackedBytes is the PMOVMSKB mnemonic.
	OperationMoveMaskPackedBytes = "PMOVMSKB"

	// OperationMoveOpmask16Bits moves a 16-bit AVX-512 mask between a mask register and
	// another register or memory.
	OperationMoveOpmask16Bits = "KMOVW"

	// OperationMovePackedSinglesHighToLow is the MOVHLPS mnemonic: copy the two high 32-bit
	// floats of the source XMM into the two low lanes of the destination.
	OperationMovePackedSinglesHighToLow = "MOVHLPS"

	// OperationMoveScalarDouble is the MOVSD mnemonic: move a scalar 64-bit float between
	// memory and an XMM register.
	OperationMoveScalarDouble = "MOVSD"

	// OperationMoveScalarSingle is the MOVSS mnemonic: move a scalar 32-bit float.
	OperationMoveScalarSingle = "MOVSS"

	// OperationMoveSignExtendPackedBytesToDoublewords is the PMOVSXBD mnemonic.
	OperationMoveSignExtendPackedBytesToDoublewords = "PMOVSXBD"

	// OperationMoveSignExtendPackedBytesToQuadwords is the PMOVSXBQ mnemonic.
	OperationMoveSignExtendPackedBytesToQuadwords = "PMOVSXBQ"

	// OperationMoveSignExtendPackedBytesToWords is the PMOVSXBW mnemonic.
	OperationMoveSignExtendPackedBytesToWords = "PMOVSXBW"

	// OperationMoveSignExtendPackedDoublewordsToQuadwords is the PMOVSXDQ mnemonic.
	OperationMoveSignExtendPackedDoublewordsToQuadwords = "PMOVSXDQ"

	// OperationMoveSignExtendPackedWordsToDoublewords is the PMOVSXWD mnemonic.
	OperationMoveSignExtendPackedWordsToDoublewords = "PMOVSXWD"

	// OperationMoveSignExtendPackedWordsToQuadwords is the PMOVSXWQ mnemonic.
	OperationMoveSignExtendPackedWordsToQuadwords = "PMOVSXWQ"

	// OperationMoveUnalignedInteger is the MOVOU mnemonic.
	OperationMoveUnalignedInteger = "MOVOU"

	// OperationMoveUnalignedPackedDoubles is the MOVUPD mnemonic: move two packed 64-bit
	// floats (unaligned).
	OperationMoveUnalignedPackedDoubles = "MOVUPD"

	// OperationMoveUnalignedPackedSingles is the MOVUPS mnemonic: move four 32-bit floats
	// (unaligned).
	OperationMoveUnalignedPackedSingles = "MOVUPS"

	// OperationMoveZeroExtendPackedBytesToDoublewords is the PMOVZXBD mnemonic.
	OperationMoveZeroExtendPackedBytesToDoublewords = "PMOVZXBD"

	// OperationMoveZeroExtendPackedBytesToQuadwords is the PMOVZXBQ mnemonic.
	OperationMoveZeroExtendPackedBytesToQuadwords = "PMOVZXBQ"

	// OperationMoveZeroExtendPackedBytesToWords is the PMOVZXBW mnemonic.
	OperationMoveZeroExtendPackedBytesToWords = "PMOVZXBW"

	// OperationMoveZeroExtendPackedDoublewordsToQuadwords is the PMOVZXDQ mnemonic.
	OperationMoveZeroExtendPackedDoublewordsToQuadwords = "PMOVZXDQ"

	// OperationMoveZeroExtendPackedWordsToDoublewords is the PMOVZXWD mnemonic.
	OperationMoveZeroExtendPackedWordsToDoublewords = "PMOVZXWD"

	// OperationMoveZeroExtendPackedWordsToQuadwords is the PMOVZXWQ mnemonic.
	OperationMoveZeroExtendPackedWordsToQuadwords = "PMOVZXWQ"

	// OperationMultiplyLowPackedDoublewords is the PMULLD mnemonic.
	OperationMultiplyLowPackedDoublewords = "PMULLD"

	// OperationMultiplyLowPackedWords is the PMULLW mnemonic.
	OperationMultiplyLowPackedWords = "PMULLW"

	// OperationMultiplyPackedDoubles is the MULPD mnemonic: SSE multiply of two packed
	// 64-bit floats.
	OperationMultiplyPackedDoubles = "MULPD"

	// OperationMultiplyPackedSingles is the MULPS mnemonic: SSE multiply of four packed
	// 32-bit floats.
	OperationMultiplyPackedSingles = "MULPS"

	// OperationMultiplyScalarDouble is the MULSD mnemonic: multiply two scalar 64-bit floats
	// in the low lane of an XMM pair.
	OperationMultiplyScalarDouble = "MULSD"

	// OperationMultiplyScalarSingle is the MULSS mnemonic: SSE scalar 32-bit float multiply.
	OperationMultiplyScalarSingle = "MULSS"

	// OperationMultiplyUnsignedPackedDoublewordsToQuadwords is the PMULULQ mnemonic.
	OperationMultiplyUnsignedPackedDoublewordsToQuadwords = "PMULULQ"

	// OperationNegate64Bits is the NEGQ mnemonic: two's complement negate.
	OperationNegate64Bits = "NEGQ"

	// OperationPackSignedSaturateDoublewordsToWords is the PACKSSLW mnemonic.
	OperationPackSignedSaturateDoublewordsToWords = "PACKSSLW"

	// OperationPackSignedSaturateWordsToBytes is the PACKSSWB mnemonic.
	OperationPackSignedSaturateWordsToBytes = "PACKSSWB"

	// OperationPackUnsignedSaturateDoublewordsToWords is the PACKUSDW mnemonic.
	OperationPackUnsignedSaturateDoublewordsToWords = "PACKUSDW"

	// OperationPackUnsignedSaturateWordsToBytes is the PACKUSWB mnemonic.
	OperationPackUnsignedSaturateWordsToBytes = "PACKUSWB"

	// OperationPopulationCount32Bits is the POPCNTL mnemonic.
	OperationPopulationCount32Bits = "POPCNTL"

	// OperationPopulationCount64Bits is the POPCNTQ mnemonic.
	OperationPopulationCount64Bits = "POPCNTQ"

	// OperationReturn is the RET mnemonic emitted at the tail of each generated init/exit
	// handler body to return to the dispatcher's Go caller.
	OperationReturn = "RET"

	// OperationRoundScalarDouble is the ROUNDSD mnemonic: round a scalar 64-bit float using
	// a rounding-mode immediate.
	OperationRoundScalarDouble = "ROUNDSD"

	// OperationSetIfCarryClear is the SETCC mnemonic: set destination byte to 1 when CF=0.
	OperationSetIfCarryClear = "SETCC"

	// OperationSetIfCarrySet is the SETCS mnemonic: set destination byte to 1 when the carry
	// flag is set, otherwise 0.
	OperationSetIfCarrySet = "SETCS"

	// OperationSetIfEqual is the SETEQ mnemonic: set destination byte to 1 when the zero
	// flag is set, otherwise 0.
	OperationSetIfEqual = "SETEQ"

	// OperationSetIfHigher is the Plan 9 SETHI mnemonic (Intel SETA): set destination byte
	// to 1 when unsigned strictly greater.
	OperationSetIfHigher = "SETHI"

	// OperationSetIfLowerOrSame is the Plan 9 SETLS mnemonic (Intel SETBE): set destination
	// byte to 1 when unsigned less-or-equal (CF=1 or ZF=1).
	OperationSetIfLowerOrSame = "SETLS"

	// OperationSetIfNotEqual is the SETNE mnemonic: set destination byte to 1 when the zero
	// flag is clear, otherwise 0.
	OperationSetIfNotEqual = "SETNE"

	// OperationSetIfParityClear is the Plan 9 SETPC mnemonic (Intel SETNP): set destination
	// byte to 1 when the parity flag is clear. Used after UCOMISD to gate ordered-equal
	// comparisons.
	OperationSetIfParityClear = "SETPC"

	// OperationSetIfParitySet is the Plan 9 SETPS mnemonic (Intel SETP): set destination
	// byte to 1 when the parity flag is set. Used after UCOMISD to detect unordered (NaN)
	// results.
	OperationSetIfParitySet = "SETPS"

	// OperationShiftLeft64Bits shifts dst left by an immediate count or CL.
	OperationShiftLeft64Bits = "SHLQ"

	// OperationShiftLeftLogicalDoubleQuadword is the PSLLO mnemonic.
	OperationShiftLeftLogicalDoubleQuadword = "PSLLO"

	// OperationShiftLeftPackedDoublewords is the PSLLL mnemonic.
	OperationShiftLeftPackedDoublewords = "PSLLL"

	// OperationShiftLeftPackedQuadwords is the PSLLQ mnemonic.
	OperationShiftLeftPackedQuadwords = "PSLLQ"

	// OperationShiftLeftPackedWords is the PSLLW mnemonic.
	OperationShiftLeftPackedWords = "PSLLW"

	// OperationShiftRight32Bits shifts the low 32 bits of dst right with zero fill by an
	// immediate count or CL. A register destination has its upper 32 bits cleared.
	OperationShiftRight32Bits = "SHRL"

	// OperationShiftRight64Bits shifts dst right with zero fill by an immediate count or CL.
	OperationShiftRight64Bits = "SHRQ"

	// OperationShiftRightArithmetic64Bits shifts dst right with sign extension by an
	// immediate count or CL.
	OperationShiftRightArithmetic64Bits = "SARQ"

	// OperationShiftRightArithmeticPackedDoublewords is the PSRAL mnemonic.
	OperationShiftRightArithmeticPackedDoublewords = "PSRAL"

	// OperationShiftRightArithmeticPackedWords is the PSRAW mnemonic.
	OperationShiftRightArithmeticPackedWords = "PSRAW"

	// OperationShiftRightLogicalDoubleQuadword is the PSRLO mnemonic.
	OperationShiftRightLogicalDoubleQuadword = "PSRLO"

	// OperationShiftRightLogicalPackedDoublewords is the PSRLL mnemonic.
	OperationShiftRightLogicalPackedDoublewords = "PSRLL"

	// OperationShiftRightLogicalPackedQuadwords is the PSRLQ mnemonic.
	OperationShiftRightLogicalPackedQuadwords = "PSRLQ"

	// OperationShiftRightLogicalPackedWords is the PSRLW mnemonic.
	OperationShiftRightLogicalPackedWords = "PSRLW"

	// OperationShufflePackedBytes is the PSHUFB mnemonic.
	OperationShufflePackedBytes = "PSHUFB"

	// OperationShufflePackedDoubles is the SHUFPD mnemonic: shuffle two packed 64-bit floats
	// from two source XMM registers under an 8-bit immediate selector. Useful for
	// broadcasting a scalar via $0.
	OperationShufflePackedDoubles = "SHUFPD"

	// OperationShufflePackedDoublewords is the PSHUFD mnemonic.
	OperationShufflePackedDoublewords = "PSHUFD"

	// OperationShufflePackedSingles is the SHUFPS mnemonic: shuffle four packed 32-bit
	// floats from two source registers under an 8-bit immediate selector.
	OperationShufflePackedSingles = "SHUFPS"

	// OperationSignedDivide64Bits is the IDIVQ mnemonic: signed division of RDX:RAX by the
	// operand; quotient goes to RAX, remainder to RDX.
	OperationSignedDivide64Bits = "IDIVQ"

	// OperationSquareRootPackedDoubles is the SQRTPD mnemonic.
	OperationSquareRootPackedDoubles = "SQRTPD"

	// OperationSquareRootPackedSingles is the SQRTPS mnemonic.
	OperationSquareRootPackedSingles = "SQRTPS"

	// OperationSubtractPackedBytes is the PSUBB mnemonic.
	//
	// PSUBB X1, X0 sets X0 = X0 - X1.
	OperationSubtractPackedBytes = "PSUBB"

	// OperationSubtractPackedDoubles is the SUBPD mnemonic.
	//
	// SUBPD X1, X0 sets X0 = X0 - X1.
	OperationSubtractPackedDoubles = "SUBPD"

	// OperationSubtractPackedDoublewords is the PSUBL mnemonic.
	//
	// PSUBL X1, X0 sets X0 = X0 - X1.
	OperationSubtractPackedDoublewords = "PSUBL"

	// OperationSubtractPackedQuadwords is the PSUBQ mnemonic.
	//
	// PSUBQ X1, X0 sets X0 = X0 - X1.
	OperationSubtractPackedQuadwords = "PSUBQ"

	// OperationSubtractPackedWords is the PSUBW mnemonic.
	//
	// PSUBW X1, X0 sets X0 = X0 - X1.
	OperationSubtractPackedWords = "PSUBW"

	// OperationSubtractUnsignedSaturatePackedBytes is the PSUBUSB mnemonic.
	//
	// PSUBUSB X1, X0 sets X0 = X0 - X1, saturating at zero.
	OperationSubtractUnsignedSaturatePackedBytes = "PSUBUSB"

	// OperationSumAbsoluteDifferencesPackedBytes is the PSADBW mnemonic.
	OperationSumAbsoluteDifferencesPackedBytes = "PSADBW"

	// OperationTestPacked is the PTEST mnemonic.
	OperationTestPacked = "PTEST"

	// OperationUnorderedCompareScalarDouble sets flags by comparing the low float64 lane of
	// X0 with that of X1 in UCOMISD X1, X0. A NaN makes the comparison unordered.
	OperationUnorderedCompareScalarDouble = "UCOMISD"

	// OperationUnpackHighPackedQuadwords is the PUNPCKHQDQ mnemonic.
	OperationUnpackHighPackedQuadwords = "PUNPCKHQDQ"

	// OperationUnpackLowPackedBytes is the PUNPCKLBW mnemonic.
	OperationUnpackLowPackedBytes = "PUNPCKLBW"

	// OperationUnpackLowPackedDoublewords is the PUNPCKLLQ mnemonic.
	OperationUnpackLowPackedDoublewords = "PUNPCKLLQ"

	// OperationUnpackLowPackedQuadwords is the PUNPCKLQDQ mnemonic.
	OperationUnpackLowPackedQuadwords = "PUNPCKLQDQ"

	// OperationUnpackLowPackedWords is the PUNPCKLWL mnemonic.
	OperationUnpackLowPackedWords = "PUNPCKLWL"

	// OperationUnsignedDivide64Bits is the DIVQ mnemonic: unsigned division of RDX:RAX by
	// the operand, quotient to RAX and remainder to RDX. RDX must be zeroed beforehand.
	OperationUnsignedDivide64Bits = "DIVQ"

	// OperationUnsignedMultiply64Bits is the MULQ mnemonic.
	//
	// MULQ multiplies RAX by its unsigned operand and stores the 128-bit result in RDX:RAX.
	OperationUnsignedMultiply64Bits = "MULQ"

	// OperationBitwiseExclusiveOr32Bits is the XORL mnemonic: 32-bit exclusive OR, most
	// often used as the idiomatic zeroing of a register's full width.
	OperationBitwiseExclusiveOr32Bits = "XORL"

	// OperationSignedMultiply64Bits is the IMULQ mnemonic: 64-bit signed multiply.
	OperationSignedMultiply64Bits = "IMULQ"

	// OperationSquareRootScalarDouble is the SQRTSD mnemonic.
	OperationSquareRootScalarDouble = "SQRTSD"

	// OperationSquareRootScalarSingle is the SQRTSS mnemonic: scalar 32-bit float square
	// root.
	OperationSquareRootScalarSingle = "SQRTSS"

	// OperationSubtract64Bits subtracts src from dst in SUBQ src, dst and stores the 64-bit
	// result in dst.
	OperationSubtract64Bits = "SUBQ"

	// OperationSubtractPackedSingles is the SUBPS mnemonic.
	//
	// SUBPS X1, X0 sets X0 = X0 - X1.
	OperationSubtractPackedSingles = "SUBPS"

	// OperationSubtractScalarDouble sets the low lane of X0 to X0 - X1 in SUBSD X1, X0.
	OperationSubtractScalarDouble = "SUBSD"

	// OperationSubtractScalarSingle sets the low lane of X0 to X0 - X1 in SUBSS X1, X0.
	OperationSubtractScalarSingle = "SUBSS"

	// OperationTest64Bits is the TESTQ mnemonic: 64-bit bitwise AND that discards the result
	// and only sets EFLAGS.
	OperationTest64Bits = "TESTQ"

	// OperationTest8Bits is the TESTB mnemonic: 8-bit bitwise AND that discards the result
	// and only sets EFLAGS.
	OperationTest8Bits = "TESTB"

	// OperationUnorderedCompareScalarSingle sets flags by comparing the low float32 lane of
	// X0 with that of X1 in UCOMISS X1, X0. A NaN makes the comparison unordered.
	OperationUnorderedCompareScalarSingle = "UCOMISS"

	// OperationUnpackHighPackedDoubles is the UNPCKHPD mnemonic: interleave the high 64-bit
	// lanes of two packed-double XMM registers into the destination.
	OperationUnpackHighPackedDoubles = "UNPCKHPD"

	// OperationVexAbsolutePackedBytes is the VPABSB mnemonic.
	OperationVexAbsolutePackedBytes = "VPABSB"

	// OperationVexAbsolutePackedDoublewords is the VPABSD mnemonic.
	OperationVexAbsolutePackedDoublewords = "VPABSD"

	// OperationVexAbsolutePackedWords is the VPABSW mnemonic.
	OperationVexAbsolutePackedWords = "VPABSW"

	// OperationVexAddPackedBytes is the VPADDB mnemonic.
	OperationVexAddPackedBytes = "VPADDB"

	// OperationVexAddPackedDoubles is the VADDPD mnemonic: VEX-encoded add of four packed
	// 64-bit floats.
	OperationVexAddPackedDoubles = "VADDPD"

	// OperationVexAddPackedDoublewords is the VPADDD mnemonic.
	OperationVexAddPackedDoublewords = "VPADDD"

	// OperationVexAddPackedQuadwords is the VPADDQ mnemonic.
	OperationVexAddPackedQuadwords = "VPADDQ"

	// OperationVexAddPackedSingles is the VADDPS mnemonic: VEX-encoded add of eight packed
	// 32-bit floats.
	OperationVexAddPackedSingles = "VADDPS"

	// OperationVexAddPackedWords is the VPADDW mnemonic.
	OperationVexAddPackedWords = "VPADDW"

	// OperationVexAddScalarDouble is the VADDSD mnemonic: VEX-encoded scalar 64-bit float
	// add.
	OperationVexAddScalarDouble = "VADDSD"

	// OperationVexAddScalarSingle is the VADDSS mnemonic: VEX-encoded scalar 32-bit float
	// add.
	OperationVexAddScalarSingle = "VADDSS"

	// OperationVexAddUnsignedSaturatePackedBytes is the VPADDUSB mnemonic.
	OperationVexAddUnsignedSaturatePackedBytes = "VPADDUSB"

	// OperationVexBitwiseAndNotPacked is the VPANDN mnemonic.
	//
	// VPANDN Y1, Y2, Y0 sets Y0 = ^Y2 & Y1.
	OperationVexBitwiseAndNotPacked = "VPANDN"

	// OperationVexBitwiseAndNotPackedDoubles is the VANDNPD mnemonic.
	//
	// VANDNPD Y1, Y2, Y0 sets Y0 = ^Y2 & Y1.
	OperationVexBitwiseAndNotPackedDoubles = "VANDNPD"

	// OperationVexBitwiseAndNotPackedSingles is the VANDNPS mnemonic.
	//
	// VANDNPS Y1, Y2, Y0 sets Y0 = ^Y2 & Y1.
	OperationVexBitwiseAndNotPackedSingles = "VANDNPS"

	// OperationVexBitwiseAndPacked is the VPAND mnemonic.
	OperationVexBitwiseAndPacked = "VPAND"

	// OperationVexBitwiseAndPackedDoubles is the VANDPD mnemonic.
	OperationVexBitwiseAndPackedDoubles = "VANDPD"

	// OperationVexBitwiseAndPackedSingles is the VANDPS mnemonic.
	OperationVexBitwiseAndPackedSingles = "VANDPS"

	// OperationVexBitwiseOrPacked is the VPOR mnemonic.
	OperationVexBitwiseOrPacked = "VPOR"

	// OperationVexBitwiseOrPackedDoubles is the VORPD mnemonic.
	OperationVexBitwiseOrPackedDoubles = "VORPD"

	// OperationVexBitwiseOrPackedSingles is the VORPS mnemonic.
	OperationVexBitwiseOrPackedSingles = "VORPS"

	// OperationVexBitwiseXorPacked is the VPXOR mnemonic.
	OperationVexBitwiseXorPacked = "VPXOR"

	// OperationVexBlendVariablePackedBytes is the VPBLENDVB mnemonic.
	//
	// VPBLENDVB Y3, Y1, Y2, Y0 takes each Y0 lane from Y1 where the top bit of the Y3 lane
	// is set and from Y2 where it is clear.
	OperationVexBlendVariablePackedBytes = "VPBLENDVB"

	// OperationVexBlendVariablePackedDoubles is the VBLENDVPD mnemonic.
	//
	// VBLENDVPD Y3, Y1, Y2, Y0 takes each Y0 lane from Y1 where the top bit of the Y3 lane
	// is set and from Y2 where it is clear.
	OperationVexBlendVariablePackedDoubles = "VBLENDVPD"

	// OperationVexBlendVariablePackedSingles is the VBLENDVPS mnemonic.
	//
	// VBLENDVPS Y3, Y1, Y2, Y0 takes each Y0 lane from Y1 where the top bit of the Y3 lane
	// is set and from Y2 where it is clear.
	OperationVexBlendVariablePackedSingles = "VBLENDVPS"

	// OperationVexBroadcastByte is the VPBROADCASTB mnemonic.
	OperationVexBroadcastByte = "VPBROADCASTB"

	// OperationVexBroadcastDoubleword is the VPBROADCASTD mnemonic.
	OperationVexBroadcastDoubleword = "VPBROADCASTD"

	// OperationVexBroadcastInteger128 is the VBROADCASTI128 mnemonic.
	OperationVexBroadcastInteger128 = "VBROADCASTI128"

	// OperationVexBroadcastQuadword is the VPBROADCASTQ mnemonic.
	OperationVexBroadcastQuadword = "VPBROADCASTQ"

	// OperationVexBroadcastScalarDouble is the VBROADCASTSD mnemonic: broadcast a scalar
	// 64-bit float across all lanes of a YMM destination. Requires AVX2 when sourcing from
	// an XMM register.
	OperationVexBroadcastScalarDouble = "VBROADCASTSD"

	// OperationVexBroadcastScalarSingle is the VBROADCASTSS mnemonic: broadcast a scalar
	// 32-bit float across all lanes of an XMM/YMM destination.
	OperationVexBroadcastScalarSingle = "VBROADCASTSS"

	// OperationVexBroadcastWord is the VPBROADCASTW mnemonic.
	OperationVexBroadcastWord = "VPBROADCASTW"

	// OperationVexCompareEqualPackedBytes is the VPCMPEQB mnemonic.
	OperationVexCompareEqualPackedBytes = "VPCMPEQB"

	// OperationVexCompareEqualPackedDoublewords is the VPCMPEQD mnemonic.
	OperationVexCompareEqualPackedDoublewords = "VPCMPEQD"

	// OperationVexCompareEqualPackedQuadwords is the VPCMPEQQ mnemonic.
	OperationVexCompareEqualPackedQuadwords = "VPCMPEQQ"

	// OperationVexCompareEqualPackedWords is the VPCMPEQW mnemonic.
	OperationVexCompareEqualPackedWords = "VPCMPEQW"

	// OperationVexCompareGreaterSignedPackedBytes is the VPCMPGTB mnemonic.
	//
	// VPCMPGTB Y1, Y2, Y0 sets each Y0 lane to all ones where Y2 > Y1 (signed), else zero.
	OperationVexCompareGreaterSignedPackedBytes = "VPCMPGTB"

	// OperationVexCompareGreaterSignedPackedDoublewords is the VPCMPGTD mnemonic.
	//
	// VPCMPGTD Y1, Y2, Y0 sets each Y0 lane to all ones where Y2 > Y1 (signed), else zero.
	OperationVexCompareGreaterSignedPackedDoublewords = "VPCMPGTD"

	// OperationVexCompareGreaterSignedPackedQuadwords is the VPCMPGTQ mnemonic.
	//
	// VPCMPGTQ Y1, Y2, Y0 sets each Y0 lane to all ones where Y2 > Y1 (signed), else zero.
	OperationVexCompareGreaterSignedPackedQuadwords = "VPCMPGTQ"

	// OperationVexCompareGreaterSignedPackedWords is the VPCMPGTW mnemonic.
	//
	// VPCMPGTW Y1, Y2, Y0 sets each Y0 lane to all ones where Y2 > Y1 (signed), else zero.
	OperationVexCompareGreaterSignedPackedWords = "VPCMPGTW"

	// OperationVexComparePackedDoubles compares float64 lanes of Y2 against Y1. VCMPPD $p,
	// Y1, Y2, Y0 sets each lane of Y0 to all ones when predicate p holds and zero otherwise.
	OperationVexComparePackedDoubles = "VCMPPD"

	// OperationVexComparePackedSingles compares float32 lanes of Y2 against Y1. VCMPPS $p,
	// Y1, Y2, Y0 sets each lane of Y0 to all ones when predicate p holds and zero otherwise.
	OperationVexComparePackedSingles = "VCMPPS"

	// OperationVexConvertPackedDoublesToSingles is the VCVTPD2PSY mnemonic.
	OperationVexConvertPackedDoublesToSingles = "VCVTPD2PSY"

	// OperationVexConvertPackedDoublewordsToDoubles is the VCVTDQ2PD mnemonic.
	OperationVexConvertPackedDoublewordsToDoubles = "VCVTDQ2PD"

	// OperationVexConvertPackedDoublewordsToSingles is the VCVTDQ2PS mnemonic.
	OperationVexConvertPackedDoublewordsToSingles = "VCVTDQ2PS"

	// OperationVexConvertPackedSinglesToDoubles is the VCVTPS2PD mnemonic.
	OperationVexConvertPackedSinglesToDoubles = "VCVTPS2PD"

	// OperationVexConvertTruncatePackedDoublesToDoublewords is the VCVTTPD2DQY mnemonic.
	OperationVexConvertTruncatePackedDoublesToDoublewords = "VCVTTPD2DQY"

	// OperationVexConvertTruncatePackedSinglesToDoublewords is the VCVTTPS2DQ mnemonic.
	OperationVexConvertTruncatePackedSinglesToDoublewords = "VCVTTPS2DQ"

	// OperationVexDividePackedDoubles is the VDIVPD mnemonic.
	//
	// VDIVPD Y1, Y2, Y0 sets Y0 = Y2 / Y1.
	OperationVexDividePackedDoubles = "VDIVPD"

	// OperationVexDividePackedSingles is the VDIVPS mnemonic.
	//
	// VDIVPS Y1, Y2, Y0 sets Y0 = Y2 / Y1.
	OperationVexDividePackedSingles = "VDIVPS"

	// OperationVexDivideScalarSingle sets the low lane of X0 to X2 / X1 in VDIVSS X1, X2,
	// X0.
	OperationVexDivideScalarSingle = "VDIVSS"

	// OperationVexExtractFloat128 is the VEXTRACTF128 mnemonic: extract a 128-bit lane from
	// a 256-bit YMM source under an immediate selector.
	OperationVexExtractFloat128 = "VEXTRACTF128"

	// OperationVexExtractInteger128 is the VEXTRACTI128 mnemonic.
	OperationVexExtractInteger128 = "VEXTRACTI128"

	// OperationVexFusedMultiplyAdd231PackedDoubles computes Y0 = Y0 + Y2*Y1 over four packed
	// 64-bit floats with one rounding in VFMADD231PD Y1, Y2, Y0.
	OperationVexFusedMultiplyAdd231PackedDoubles = "VFMADD231PD"

	// OperationVexFusedMultiplyAdd231PackedSingles computes Y0 = Y0 + Y2*Y1 over eight
	// packed 32-bit floats with one rounding in VFMADD231PS Y1, Y2, Y0.
	OperationVexFusedMultiplyAdd231PackedSingles = "VFMADD231PS"

	// OperationVexFusedMultiplyAdd231ScalarSingle sets the low lane of X0 to X0 + X2*X1 with
	// one rounding in VFMADD231SS X1, X2, X0.
	OperationVexFusedMultiplyAdd231ScalarSingle = "VFMADD231SS"

	// OperationVexGatherDoublewordIndexDoublewords is the VPGATHERDD mnemonic.
	OperationVexGatherDoublewordIndexDoublewords = "VPGATHERDD"

	// OperationVexGatherDoublewordIndexPackedDoubles is the VGATHERDPD mnemonic.
	OperationVexGatherDoublewordIndexPackedDoubles = "VGATHERDPD"

	// OperationVexGatherDoublewordIndexPackedSingles is the VGATHERDPS mnemonic.
	OperationVexGatherDoublewordIndexPackedSingles = "VGATHERDPS"

	// OperationVexGatherDoublewordIndexQuadwords is the VPGATHERDQ mnemonic.
	OperationVexGatherDoublewordIndexQuadwords = "VPGATHERDQ"

	// OperationVexGatherQuadwordIndexDoublewords is the VPGATHERQD mnemonic.
	OperationVexGatherQuadwordIndexDoublewords = "VPGATHERQD"

	// OperationVexGatherQuadwordIndexQuadwords is the VPGATHERQQ mnemonic.
	OperationVexGatherQuadwordIndexQuadwords = "VPGATHERQQ"

	// OperationVexInsertInteger128 is the VINSERTI128 mnemonic.
	OperationVexInsertInteger128 = "VINSERTI128"

	// OperationVexMaximumPackedDoubles is the VMAXPD mnemonic.
	//
	// VMAXPD Y1, Y2, Y0 sets each Y0 lane to the larger of Y2 and Y1, returning Y1 when
	// either is NaN or both are zero.
	OperationVexMaximumPackedDoubles = "VMAXPD"

	// OperationVexMaximumPackedSingles is the VMAXPS mnemonic.
	//
	// VMAXPS Y1, Y2, Y0 sets each Y0 lane to the larger of Y2 and Y1, returning Y1 when
	// either is NaN or both are zero.
	OperationVexMaximumPackedSingles = "VMAXPS"

	// OperationVexMaximumSignedPackedBytes is the VPMAXSB mnemonic.
	OperationVexMaximumSignedPackedBytes = "VPMAXSB"

	// OperationVexMaximumSignedPackedDoublewords is the VPMAXSD mnemonic.
	OperationVexMaximumSignedPackedDoublewords = "VPMAXSD"

	// OperationVexMaximumSignedPackedWords is the VPMAXSW mnemonic.
	OperationVexMaximumSignedPackedWords = "VPMAXSW"

	// OperationVexMaximumUnsignedPackedBytes is the VPMAXUB mnemonic.
	OperationVexMaximumUnsignedPackedBytes = "VPMAXUB"

	// OperationVexMaximumUnsignedPackedDoublewords is the VPMAXUD mnemonic.
	OperationVexMaximumUnsignedPackedDoublewords = "VPMAXUD"

	// OperationVexMaximumUnsignedPackedWords is the VPMAXUW mnemonic.
	OperationVexMaximumUnsignedPackedWords = "VPMAXUW"

	// OperationVexMinimumPackedDoubles is the VMINPD mnemonic.
	//
	// VMINPD Y1, Y2, Y0 sets each Y0 lane to the smaller of Y2 and Y1, returning Y1 when
	// either is NaN or both are zero.
	OperationVexMinimumPackedDoubles = "VMINPD"

	// OperationVexMinimumPackedSingles is the VMINPS mnemonic.
	//
	// VMINPS Y1, Y2, Y0 sets each Y0 lane to the smaller of Y2 and Y1, returning Y1 when
	// either is NaN or both are zero.
	OperationVexMinimumPackedSingles = "VMINPS"

	// OperationVexMinimumSignedPackedBytes is the VPMINSB mnemonic.
	OperationVexMinimumSignedPackedBytes = "VPMINSB"

	// OperationVexMinimumSignedPackedDoublewords is the VPMINSD mnemonic.
	OperationVexMinimumSignedPackedDoublewords = "VPMINSD"

	// OperationVexMinimumSignedPackedWords is the VPMINSW mnemonic.
	OperationVexMinimumSignedPackedWords = "VPMINSW"

	// OperationVexMinimumUnsignedPackedBytes is the VPMINUB mnemonic.
	OperationVexMinimumUnsignedPackedBytes = "VPMINUB"

	// OperationVexMinimumUnsignedPackedDoublewords is the VPMINUD mnemonic.
	OperationVexMinimumUnsignedPackedDoublewords = "VPMINUD"

	// OperationVexMinimumUnsignedPackedWords is the VPMINUW mnemonic.
	OperationVexMinimumUnsignedPackedWords = "VPMINUW"

	// OperationVexMove32Bits moves 32 bits between the low lane of an XMM register and
	// memory or a general-purpose register.
	OperationVexMove32Bits = "VMOVD"

	// OperationVexMoveMaskPackedBytes is the VPMOVMSKB mnemonic.
	OperationVexMoveMaskPackedBytes = "VPMOVMSKB"

	// OperationVexMoveMaskPackedSingles packs the sign bits of float32 lanes into a
	// general-purpose register.
	OperationVexMoveMaskPackedSingles = "VMOVMSKPS"

	// OperationVexMoveScalarDouble is the VMOVSD mnemonic: VEX-encoded move of a scalar
	// 64-bit float.
	OperationVexMoveScalarDouble = "VMOVSD"

	// OperationVexMoveScalarSingle is the VMOVSS mnemonic: VEX-encoded move of a scalar
	// 32-bit float.
	OperationVexMoveScalarSingle = "VMOVSS"

	// OperationVexMoveSignExtendPackedBytesToDoublewords is the VPMOVSXBD mnemonic.
	OperationVexMoveSignExtendPackedBytesToDoublewords = "VPMOVSXBD"

	// OperationVexMoveSignExtendPackedBytesToQuadwords is the VPMOVSXBQ mnemonic.
	OperationVexMoveSignExtendPackedBytesToQuadwords = "VPMOVSXBQ"

	// OperationVexMoveSignExtendPackedBytesToWords is the VPMOVSXBW mnemonic.
	OperationVexMoveSignExtendPackedBytesToWords = "VPMOVSXBW"

	// OperationVexMoveSignExtendPackedDoublewordsToQuadwords is the VPMOVSXDQ mnemonic.
	OperationVexMoveSignExtendPackedDoublewordsToQuadwords = "VPMOVSXDQ"

	// OperationVexMoveSignExtendPackedWordsToDoublewords is the VPMOVSXWD mnemonic.
	OperationVexMoveSignExtendPackedWordsToDoublewords = "VPMOVSXWD"

	// OperationVexMoveSignExtendPackedWordsToQuadwords is the VPMOVSXWQ mnemonic.
	OperationVexMoveSignExtendPackedWordsToQuadwords = "VPMOVSXWQ"

	// OperationVexMoveUnalignedInteger is the VMOVDQU mnemonic.
	OperationVexMoveUnalignedInteger = "VMOVDQU"

	// OperationVexMoveUnalignedPackedDoubles is the VMOVUPD mnemonic: VEX-encoded move of
	// four packed 64-bit floats (unaligned).
	OperationVexMoveUnalignedPackedDoubles = "VMOVUPD"

	// OperationVexMoveUnalignedPackedSingles is the VMOVUPS mnemonic: VEX-encoded move of
	// eight packed 32-bit floats (unaligned).
	OperationVexMoveUnalignedPackedSingles = "VMOVUPS"

	// OperationVexMoveZeroExtendPackedBytesToDoublewords is the VPMOVZXBD mnemonic.
	OperationVexMoveZeroExtendPackedBytesToDoublewords = "VPMOVZXBD"

	// OperationVexMoveZeroExtendPackedBytesToQuadwords is the VPMOVZXBQ mnemonic.
	OperationVexMoveZeroExtendPackedBytesToQuadwords = "VPMOVZXBQ"

	// OperationVexMoveZeroExtendPackedBytesToWords is the VPMOVZXBW mnemonic.
	OperationVexMoveZeroExtendPackedBytesToWords = "VPMOVZXBW"

	// OperationVexMoveZeroExtendPackedDoublewordsToQuadwords is the VPMOVZXDQ mnemonic.
	OperationVexMoveZeroExtendPackedDoublewordsToQuadwords = "VPMOVZXDQ"

	// OperationVexMoveZeroExtendPackedWordsToDoublewords is the VPMOVZXWD mnemonic.
	OperationVexMoveZeroExtendPackedWordsToDoublewords = "VPMOVZXWD"

	// OperationVexMoveZeroExtendPackedWordsToQuadwords is the VPMOVZXWQ mnemonic.
	OperationVexMoveZeroExtendPackedWordsToQuadwords = "VPMOVZXWQ"

	// OperationVexMultiplyLowPackedDoublewords is the VPMULLD mnemonic.
	OperationVexMultiplyLowPackedDoublewords = "VPMULLD"

	// OperationVexMultiplyLowPackedWords is the VPMULLW mnemonic.
	OperationVexMultiplyLowPackedWords = "VPMULLW"

	// OperationVexMultiplyPackedDoubles is the VMULPD mnemonic: VEX-encoded multiply of four
	// packed 64-bit floats.
	OperationVexMultiplyPackedDoubles = "VMULPD"

	// OperationVexMultiplyPackedSingles is the VMULPS mnemonic: VEX-encoded multiply of
	// eight packed 32-bit floats.
	OperationVexMultiplyPackedSingles = "VMULPS"

	// OperationVexMultiplyScalarDouble is the VMULSD mnemonic: VEX-encoded scalar 64-bit
	// float multiply.
	OperationVexMultiplyScalarDouble = "VMULSD"

	// OperationVexMultiplyScalarSingle is the VMULSS mnemonic: VEX-encoded scalar 32-bit
	// float multiply.
	OperationVexMultiplyScalarSingle = "VMULSS"

	// OperationVexMultiplyUnsignedPackedDoublewordsToQuadwords is the VPMULUDQ mnemonic.
	OperationVexMultiplyUnsignedPackedDoublewordsToQuadwords = "VPMULUDQ"

	// OperationVexPackSignedSaturateDoublewordsToWords is the VPACKSSDW mnemonic.
	OperationVexPackSignedSaturateDoublewordsToWords = "VPACKSSDW"

	// OperationVexPackSignedSaturateWordsToBytes is the VPACKSSWB mnemonic.
	OperationVexPackSignedSaturateWordsToBytes = "VPACKSSWB"

	// OperationVexPackUnsignedSaturateDoublewordsToWords is the VPACKUSDW mnemonic.
	OperationVexPackUnsignedSaturateDoublewordsToWords = "VPACKUSDW"

	// OperationVexPackUnsignedSaturateWordsToBytes is the VPACKUSWB mnemonic.
	OperationVexPackUnsignedSaturateWordsToBytes = "VPACKUSWB"

	// OperationVexPermuteDoublewords gathers 32-bit lanes from Y1 into Y0 using indices from
	// Y2 in VPERMD Y1, Y2, Y0.
	OperationVexPermuteDoublewords = "VPERMD"

	// OperationVexPermuteQuadwords is the VPERMQ mnemonic.
	OperationVexPermuteQuadwords = "VPERMQ"

	// OperationVexShiftLeftPackedDoublewords is the VPSLLD mnemonic.
	OperationVexShiftLeftPackedDoublewords = "VPSLLD"

	// OperationVexShiftLeftPackedQuadwords is the VPSLLQ mnemonic.
	OperationVexShiftLeftPackedQuadwords = "VPSLLQ"

	// OperationVexShiftLeftPackedWords is the VPSLLW mnemonic.
	OperationVexShiftLeftPackedWords = "VPSLLW"

	// OperationVexShiftLeftVariablePackedDoublewords is the VPSLLVD mnemonic.
	//
	// VPSLLVD Y1, Y2, Y0 shifts each Y2 lane left by the count in the matching Y1 lane.
	OperationVexShiftLeftVariablePackedDoublewords = "VPSLLVD"

	// OperationVexShiftLeftVariablePackedQuadwords is the VPSLLVQ mnemonic.
	//
	// VPSLLVQ Y1, Y2, Y0 shifts each Y2 lane left by the count in the matching Y1 lane.
	OperationVexShiftLeftVariablePackedQuadwords = "VPSLLVQ"

	// OperationVexShiftRightArithmeticPackedDoublewords is the VPSRAD mnemonic.
	OperationVexShiftRightArithmeticPackedDoublewords = "VPSRAD"

	// OperationVexShiftRightArithmeticPackedWords is the VPSRAW mnemonic.
	OperationVexShiftRightArithmeticPackedWords = "VPSRAW"

	// OperationVexShiftRightArithmeticVariablePackedDoublewords is the VPSRAVD mnemonic.
	//
	// VPSRAVD Y1, Y2, Y0 shifts each Y2 lane right arithmetically by the count in the
	// matching Y1 lane.
	OperationVexShiftRightArithmeticVariablePackedDoublewords = "VPSRAVD"

	// OperationVexShiftRightLogicalPackedDoublewords is the VPSRLD mnemonic.
	OperationVexShiftRightLogicalPackedDoublewords = "VPSRLD"

	// OperationVexShiftRightLogicalPackedQuadwords is the VPSRLQ mnemonic.
	OperationVexShiftRightLogicalPackedQuadwords = "VPSRLQ"

	// OperationVexShiftRightLogicalPackedWords is the VPSRLW mnemonic.
	OperationVexShiftRightLogicalPackedWords = "VPSRLW"

	// OperationVexShiftRightLogicalVariablePackedDoublewords is the VPSRLVD mnemonic.
	//
	// VPSRLVD Y1, Y2, Y0 shifts each Y2 lane right by the count in the matching Y1 lane.
	OperationVexShiftRightLogicalVariablePackedDoublewords = "VPSRLVD"

	// OperationVexShiftRightLogicalVariablePackedQuadwords is the VPSRLVQ mnemonic.
	//
	// VPSRLVQ Y1, Y2, Y0 shifts each Y2 lane right by the count in the matching Y1 lane.
	OperationVexShiftRightLogicalVariablePackedQuadwords = "VPSRLVQ"

	// OperationVexShufflePackedBytes is the VPSHUFB mnemonic.
	OperationVexShufflePackedBytes = "VPSHUFB"

	// OperationVexShufflePackedDoubles is the VSHUFPD mnemonic: shuffle packed 64-bit floats
	// under an immediate selector.
	OperationVexShufflePackedDoubles = "VSHUFPD"

	// OperationVexShufflePackedDoublewords is the VPSHUFD mnemonic.
	OperationVexShufflePackedDoublewords = "VPSHUFD"

	// OperationVexShufflePackedSingles is the VSHUFPS mnemonic: shuffle packed 32-bit floats
	// under an immediate selector.
	OperationVexShufflePackedSingles = "VSHUFPS"

	// OperationVexSquareRootPackedDoubles is the VSQRTPD mnemonic.
	OperationVexSquareRootPackedDoubles = "VSQRTPD"

	// OperationVexSquareRootPackedSingles is the VSQRTPS mnemonic.
	OperationVexSquareRootPackedSingles = "VSQRTPS"

	// OperationVexSquareRootScalarSingle is the VSQRTSS mnemonic: VEX-encoded scalar 32-bit
	// float square root.
	OperationVexSquareRootScalarSingle = "VSQRTSS"

	// OperationVexSubtractPackedBytes is the VPSUBB mnemonic.
	//
	// VPSUBB Y1, Y2, Y0 sets Y0 = Y2 - Y1.
	OperationVexSubtractPackedBytes = "VPSUBB"

	// OperationVexSubtractPackedDoubles is the VSUBPD mnemonic.
	//
	// VSUBPD Y1, Y2, Y0 sets Y0 = Y2 - Y1.
	OperationVexSubtractPackedDoubles = "VSUBPD"

	// OperationVexSubtractPackedDoublewords is the VPSUBD mnemonic.
	//
	// VPSUBD Y1, Y2, Y0 sets Y0 = Y2 - Y1.
	OperationVexSubtractPackedDoublewords = "VPSUBD"

	// OperationVexSubtractPackedQuadwords is the VPSUBQ mnemonic.
	//
	// VPSUBQ Y1, Y2, Y0 sets Y0 = Y2 - Y1.
	OperationVexSubtractPackedQuadwords = "VPSUBQ"

	// OperationVexSubtractPackedSingles is the VSUBPS mnemonic.
	//
	// VSUBPS Y1, Y2, Y0 sets Y0 = Y2 - Y1.
	OperationVexSubtractPackedSingles = "VSUBPS"

	// OperationVexSubtractPackedWords is the VPSUBW mnemonic.
	//
	// VPSUBW Y1, Y2, Y0 sets Y0 = Y2 - Y1.
	OperationVexSubtractPackedWords = "VPSUBW"

	// OperationVexSubtractScalarSingle sets the low lane of X0 to X2 - X1 in VSUBSS X1, X2,
	// X0.
	OperationVexSubtractScalarSingle = "VSUBSS"

	// OperationVexSumAbsoluteDifferencesPackedBytes is the VPSADBW mnemonic.
	OperationVexSumAbsoluteDifferencesPackedBytes = "VPSADBW"

	// OperationVexTestPacked is the VPTEST mnemonic.
	OperationVexTestPacked = "VPTEST"

	// OperationVexUnorderedCompareScalarSingle sets flags by comparing the low float32 lane
	// of X0 with that of X1 in VUCOMISS X1, X0. A NaN makes the comparison unordered.
	OperationVexUnorderedCompareScalarSingle = "VUCOMISS"

	// OperationVexXorPackedDoubles is the VXORPD mnemonic: VEX-encoded bitwise XOR of four
	// packed 64-bit floats.
	OperationVexXorPackedDoubles = "VXORPD"

	// OperationVexXorPackedSingles is the VXORPS mnemonic: VEX-encoded bitwise XOR of eight
	// packed 32-bit floats.
	OperationVexXorPackedSingles = "VXORPS"

	// OperationVexZeroUpper is the VZEROUPPER mnemonic: clears the upper halves of all YMM
	// registers to avoid SSE/AVX transition penalties.
	OperationVexZeroUpper = "VZEROUPPER"

	// OperationXorPackedDoubles is the XORPD mnemonic: bitwise XOR of two packed 64-bit
	// float vectors.
	OperationXorPackedDoubles = "XORPD"

	// OperationXorPackedSingles is the XORPS mnemonic: SSE bitwise XOR of four packed 32-bit
	// floats.
	OperationXorPackedSingles = "XORPS"
)
