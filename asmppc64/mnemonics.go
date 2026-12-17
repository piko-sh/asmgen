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

package asmppc64

const (
	// DirectiveData defines static read-only data bytes at a symbol offset.
	DirectiveData = "DATA"

	// DirectiveGlobal declares a global or file-local symbol and its size.
	DirectiveGlobal = "GLOBL"

	// DirectiveProgramCounterAlign aligns the next instruction to a power-of-two byte
	// boundary ($8, $16, $32 or $64 on ppc64).
	DirectiveProgramCounterAlign = "PCALIGN"

	// DirectiveWord emits a raw 32-bit instruction word in target instruction byte order.
	DirectiveWord = "WORD"

	// DirectiveDoubleWord emits a raw 64-bit data word.
	DirectiveDoubleWord = "DWORD"

	// OperationMove64Bits moves a 64-bit doubleword between registers or memory (MOVD).
	// Memory displacements must be multiples of 4 below POWER10, and within the DS-form
	// range [-32768, 32767] on POWER10, where larger displacements use prefixed forms.
	OperationMove64Bits = "MOVD"

	// OperationMove64BitsUpdate moves a 64-bit doubleword and updates the base register
	// (MOVDU). The base register must not be R0 and must differ from the target register on
	// loads.
	OperationMove64BitsUpdate = "MOVDU"

	// OperationMoveSigned32Bits moves a 32-bit word with sign extension on loads (MOVW).
	OperationMoveSigned32Bits = "MOVW"

	// OperationMoveUnsigned32Bits moves a 32-bit word with zero extension on loads (MOVWZ).
	OperationMoveUnsigned32Bits = "MOVWZ"

	// OperationMoveSigned32BitsUpdate stores a 32-bit word and updates the base register.
	//
	// PowerPC has no signed D-form load with update for this width. Use MOVWZU for unsigned
	// loads.
	OperationMoveSigned32BitsUpdate = "MOVWU"

	// OperationMoveUnsigned32BitsUpdate moves a 32-bit unsigned word with base update
	// (MOVWZU).
	OperationMoveUnsigned32BitsUpdate = "MOVWZU"

	// OperationMoveSigned16Bits moves a 16-bit halfword with sign extension on loads (MOVH).
	OperationMoveSigned16Bits = "MOVH"

	// OperationMoveUnsigned16Bits moves a 16-bit halfword with zero extension on loads
	// (MOVHZ).
	OperationMoveUnsigned16Bits = "MOVHZ"

	// OperationMoveSigned16BitsUpdate moves a 16-bit signed halfword with base update
	// (MOVHU).
	OperationMoveSigned16BitsUpdate = "MOVHU"

	// OperationMoveUnsigned16BitsUpdate moves a 16-bit unsigned halfword with base update
	// (MOVHZU).
	OperationMoveUnsigned16BitsUpdate = "MOVHZU"

	// OperationMoveSigned8Bits moves an 8-bit byte with sign extension on loads (MOVB).
	OperationMoveSigned8Bits = "MOVB"

	// OperationMoveUnsigned8Bits moves an 8-bit byte with zero extension on loads (MOVBZ).
	OperationMoveUnsigned8Bits = "MOVBZ"

	// OperationMoveSigned8BitsUpdate moves an 8-bit signed byte with base update (MOVBU).
	OperationMoveSigned8BitsUpdate = "MOVBU"

	// OperationMoveUnsigned8BitsUpdate moves an 8-bit unsigned byte with base update
	// (MOVBZU).
	OperationMoveUnsigned8BitsUpdate = "MOVBZU"

	// OperationMove64BitsByteReversed performs a byte-reversed 64-bit load or store
	// (MOVDBR).
	//
	// Memory operands must have zero displacement, such as (R3) or (R3)(R0).
	OperationMove64BitsByteReversed = "MOVDBR"

	// OperationMove32BitsByteReversed performs a byte-reversed 32-bit load or store
	// (MOVWBR).
	//
	// Memory operands must have zero displacement, such as (R3) or (R3)(R0).
	OperationMove32BitsByteReversed = "MOVWBR"

	// OperationMove16BitsByteReversed performs a byte-reversed 16-bit load or store
	// (MOVHBR).
	//
	// Memory operands must have zero displacement, such as (R3) or (R3)(R0).
	OperationMove16BitsByteReversed = "MOVHBR"

	// OperationByteReverse64Bits reverses all 8 bytes of a 64-bit register (BRD, POWER10).
	OperationByteReverse64Bits = "BRD"

	// OperationByteReverse32Bits reverses the bytes within each 32-bit word (BRW, POWER10).
	OperationByteReverse32Bits = "BRW"

	// OperationByteReverse16Bits reverses the bytes within each 16-bit halfword (BRH,
	// POWER10).
	OperationByteReverse16Bits = "BRH"

	// OperationFloatMove64Bits moves a 64-bit floating-point value (FMOVD).
	OperationFloatMove64Bits = "FMOVD"

	// OperationFloatMove32Bits moves a 32-bit floating-point value (FMOVS).
	OperationFloatMove32Bits = "FMOVS"

	// OperationFloatMove64BitsUpdate moves a 64-bit floating-point value and updates the
	// base register (FMOVDU).
	OperationFloatMove64BitsUpdate = "FMOVDU"

	// OperationFloatMove32BitsUpdate moves a 32-bit floating-point value and updates the
	// base register (FMOVSU).
	OperationFloatMove32BitsUpdate = "FMOVSU"

	// OperationAdd computes Rd = Ra + Rb in ADD Rb, Ra, Rd.
	OperationAdd = "ADD"

	// OperationAddImmediateShifted adds a 16-bit immediate shifted left by 16 bits (ADDIS).
	OperationAddImmediateShifted = "ADDIS"

	// OperationAddCarry adds two values and sets the carry bit (ADDC).
	OperationAddCarry = "ADDC"

	// OperationAddExtended adds two values and the carry bit (ADDE).
	OperationAddExtended = "ADDE"

	// OperationAddZeroExtended adds the carry bit to a register (ADDZE).
	OperationAddZeroExtended = "ADDZE"

	// OperationAddExtendedAlternateCarry adds two values and the OV bit used as an alternate
	// carry (ADDEX, POWER9). ADDEX Ra, Rb, $0, Rd computes Rd = Ra + Rb + OV.
	OperationAddExtendedAlternateCarry = "ADDEX"

	// OperationSubtract subtracts two values. In Go Plan 9 syntax, SUB Rb, Ra, Rd computes
	// Rd = Ra - Rb (second source minus first source).
	OperationSubtract = "SUB"

	// OperationSubtractCarry subtracts two values and sets the carry bit. In Go Plan 9
	// syntax, SUBC Rb, Ra, Rd computes Rd = Ra - Rb.
	OperationSubtractCarry = "SUBC"

	// OperationSubtractExtended subtracts with borrow. In Go Plan 9 syntax, SUBE Rb, Ra, Rd
	// computes Rd = Ra - Rb + CA - 1.
	OperationSubtractExtended = "SUBE"

	// OperationNegate computes Rd = -Ra in NEG Ra, Rd.
	OperationNegate = "NEG"

	// OperationMultiplyLow64Bits computes the low 64 bits of Ra * Rb (MULLD).
	OperationMultiplyLow64Bits = "MULLD"

	// OperationMultiplyLow32Bits computes the low 32 bits of Ra * Rb (MULLW).
	OperationMultiplyLow32Bits = "MULLW"

	// OperationMultiplyHighSigned64Bits computes the high 64 bits of signed Ra * Rb (MULHD).
	OperationMultiplyHighSigned64Bits = "MULHD"

	// OperationMultiplyHighUnsigned64Bits computes the high 64 bits of unsigned Ra * Rb
	// (MULHDU).
	OperationMultiplyHighUnsigned64Bits = "MULHDU"

	// OperationMultiplyAddLow64Bits computes the low 64 bits of a multiply-add (MADDLD,
	// POWER9). MADDLD Ra, Rb, Rc, Rd computes Rd = Ra*Rb + Rc.
	OperationMultiplyAddLow64Bits = "MADDLD"

	// OperationMultiplyAddHighSigned64Bits computes the high 64 bits of a signed
	// multiply-add on POWER9 using MADDHD Ra, Rb, Rc, Rd.
	OperationMultiplyAddHighSigned64Bits = "MADDHD"

	// OperationMultiplyAddHighUnsigned64Bits computes the high 64 bits of an unsigned
	// multiply-add on POWER9 using MADDHDU Ra, Rb, Rc, Rd.
	OperationMultiplyAddHighUnsigned64Bits = "MADDHDU"

	// OperationDivideSigned64Bits performs signed 64-bit division. In Go Plan 9 syntax, DIVD
	// Rb, Ra, Rd computes Rd = Ra / Rb (second source divided by first source).
	OperationDivideSigned64Bits = "DIVD"

	// OperationDivideUnsigned64Bits performs unsigned 64-bit division. In Go Plan 9 syntax,
	// DIVDU Rb, Ra, Rd computes Rd = Ra / Rb (second source divided by first source).
	OperationDivideUnsigned64Bits = "DIVDU"

	// OperationDivideSigned32Bits performs signed 32-bit division. In Go Plan 9 syntax, DIVW
	// Rb, Ra, Rd computes Rd = Ra / Rb.
	OperationDivideSigned32Bits = "DIVW"

	// OperationDivideUnsigned32Bits performs unsigned 32-bit division. In Go Plan 9 syntax,
	// DIVWU Rb, Ra, Rd computes Rd = Ra / Rb.
	OperationDivideUnsigned32Bits = "DIVWU"

	// OperationModuloSigned64Bits computes signed 64-bit remainder (POWER9). In Go Plan 9
	// syntax, MODSD Rb, Ra, Rd computes Rd = Ra % Rb.
	OperationModuloSigned64Bits = "MODSD"

	// OperationModuloUnsigned64Bits computes unsigned 64-bit remainder (POWER9). In Go Plan
	// 9 syntax, MODUD Rb, Ra, Rd computes Rd = Ra % Rb.
	OperationModuloUnsigned64Bits = "MODUD"

	// OperationModuloSigned32Bits computes signed 32-bit remainder (POWER9). In Go Plan 9
	// syntax, MODSW Rb, Ra, Rd computes Rd = Ra % Rb.
	OperationModuloSigned32Bits = "MODSW"

	// OperationModuloUnsigned32Bits computes unsigned 32-bit remainder (POWER9). In Go Plan
	// 9 syntax, MODUW Rb, Ra, Rd computes Rd = Ra % Rb.
	OperationModuloUnsigned32Bits = "MODUW"

	// OperationAnd computes Rd = Ra & Rb in AND Rb, Ra, Rd.
	OperationAnd = "AND"

	// OperationAndSetCondition computes bitwise AND and updates CR0 (ANDCC).
	OperationAndSetCondition = "ANDCC"

	// OperationAndImmediateShifted computes bitwise AND with a shifted 16-bit immediate and
	// updates CR0 (ANDISCC).
	OperationAndImmediateShifted = "ANDISCC"

	// OperationAndNot computes bitwise AND-NOT. In Go Plan 9 syntax, ANDN Rb, Ra, Rd
	// computes Rd = Ra &^ Rb (second source AND NOT first source).
	OperationAndNot = "ANDN"

	// OperationOr computes Rd = Ra | Rb in OR Rb, Ra, Rd.
	OperationOr = "OR"

	// OperationOrImmediateShifted computes bitwise OR with a shifted 16-bit immediate
	// (ORIS).
	OperationOrImmediateShifted = "ORIS"

	// OperationOrNot computes bitwise OR-NOT. In Go Plan 9 syntax, ORN Rb, Ra, Rd computes
	// Rd = Ra | ^Rb.
	OperationOrNot = "ORN"

	// OperationExclusiveOr computes Rd = Ra ^ Rb in XOR Rb, Ra, Rd.
	OperationExclusiveOr = "XOR"

	// OperationExclusiveOrImmediateShifted computes bitwise XOR with a shifted 16-bit
	// immediate (XORIS).
	OperationExclusiveOrImmediateShifted = "XORIS"

	// OperationNor computes Rd = ^(Ra | Rb) in NOR Rb, Ra, Rd.
	OperationNor = "NOR"

	// OperationEquivalence computes Rd = ^(Ra ^ Rb) in EQV Rb, Ra, Rd.
	OperationEquivalence = "EQV"

	// OperationShiftLeft64Bits shifts a 64-bit value left. In Go Plan 9 syntax, SLD shift,
	// Ra, Rd computes Rd = Ra << shift.
	OperationShiftLeft64Bits = "SLD"

	// OperationShiftRightLogical64Bits shifts a 64-bit value right logically. In Go Plan 9
	// syntax, SRD shift, Ra, Rd computes Rd = uint64(Ra) >> shift.
	OperationShiftRightLogical64Bits = "SRD"

	// OperationShiftRightArithmetic64Bits shifts a 64-bit value right arithmetically. In Go
	// Plan 9 syntax, SRAD shift, Ra, Rd computes Rd = int64(Ra) >> shift.
	OperationShiftRightArithmetic64Bits = "SRAD"

	// OperationShiftLeft32Bits shifts a 32-bit value left. In Go Plan 9 syntax, SLW shift,
	// Ra, Rd computes Rd = uint32(Ra) << shift.
	OperationShiftLeft32Bits = "SLW"

	// OperationShiftRightLogical32Bits shifts a 32-bit value right logically. In Go Plan 9
	// syntax, SRW shift, Ra, Rd computes Rd = uint32(Ra) >> shift.
	OperationShiftRightLogical32Bits = "SRW"

	// OperationShiftRightArithmetic32Bits shifts a 32-bit value right arithmetically. In Go
	// Plan 9 syntax, SRAW shift, Ra, Rd computes Rd = int32(Ra) >> shift.
	OperationShiftRightArithmetic32Bits = "SRAW"

	// OperationShiftLeft64BitsSetCondition shifts a 64-bit value left and updates CR0
	// (SLDCC).
	OperationShiftLeft64BitsSetCondition = "SLDCC"

	// OperationShiftRightLogical64BitsSetCondition shifts a 64-bit value right logically and
	// updates CR0 (SRDCC).
	OperationShiftRightLogical64BitsSetCondition = "SRDCC"

	// OperationShiftRightArithmetic64BitsSetCondition shifts a 64-bit value right
	// arithmetically and updates CR0 (SRADCC).
	OperationShiftRightArithmetic64BitsSetCondition = "SRADCC"

	// OperationShiftLeft32BitsSetCondition shifts a 32-bit value left and updates CR0
	// (SLWCC).
	OperationShiftLeft32BitsSetCondition = "SLWCC"

	// OperationShiftRightLogical32BitsSetCondition shifts a 32-bit value right logically and
	// updates CR0 (SRWCC).
	OperationShiftRightLogical32BitsSetCondition = "SRWCC"

	// OperationShiftRightArithmetic32BitsSetCondition shifts a 32-bit value right
	// arithmetically and updates CR0 (SRAWCC).
	OperationShiftRightArithmetic32BitsSetCondition = "SRAWCC"

	// OperationSignExtend32BitsShiftLeftImmediate sign-extends the low 32 bits of Ra and
	// shifts the result left on POWER9 using EXTSWSLI $sh, Ra, Rd.
	OperationSignExtend32BitsShiftLeftImmediate = "EXTSWSLI"

	// OperationSignExtend32BitsShiftLeftImmediateSetCondition is
	// OperationSignExtend32BitsShiftLeftImmediate that also updates CR0 (EXTSWSLICC,
	// POWER9).
	OperationSignExtend32BitsShiftLeftImmediateSetCondition = "EXTSWSLICC"

	// OperationRotateLeftDoublewordClearLeft rotates left by a register count and masks low
	// bits in RLDCL shiftReg, Ra, $mask, Rd.
	//
	// The mask must run to bit 63, such as $0xff. Always use a register shift count and
	// RLDICL for immediate shifts.
	OperationRotateLeftDoublewordClearLeft = "RLDCL"

	// OperationRotateLeftDoublewordClearLeftSetCondition is
	// OperationRotateLeftDoublewordClearLeft that also updates CR0 (RLDCLCC).
	//
	// Go's assembler encodes the shift register number as an immediate shift, so the handler
	// validator rejects it.
	OperationRotateLeftDoublewordClearLeftSetCondition = "RLDCLCC"

	// OperationRotateLeftDoublewordClearRight rotates left by a register count and masks
	// high bits in RLDCR shiftReg, Ra, $mask, Rd (mask must start at bit 0 and fit in a
	// signed 32-bit constant, such as $0xffffffffffffff00).
	OperationRotateLeftDoublewordClearRight = "RLDCR"

	// OperationRotateLeftDoublewordImmediateClearLeft rotates left by an immediate count and
	// clears bits before mb in RLDICL $sh, Ra, $mb, Rd.
	OperationRotateLeftDoublewordImmediateClearLeft = "RLDICL"

	// OperationRotateLeftDoublewordImmediateClearRight rotates left by an immediate count
	// and clears bits after me in RLDICR $sh, Ra, $me, Rd.
	OperationRotateLeftDoublewordImmediateClearRight = "RLDICR"

	// OperationRotateLeftDoublewordImmediateClear rotates left by an immediate count and
	// clears both ends in RLDIC $sh, Ra, $mb, Rd.
	OperationRotateLeftDoublewordImmediateClear = "RLDIC"

	// OperationRotateLeftDoublewordImmediateMaskInsert rotates left and inserts under a mask
	// in RLDIMI $sh, Ra, $mb, Rd.
	OperationRotateLeftDoublewordImmediateMaskInsert = "RLDIMI"

	// OperationRotateLeftWordAndMask rotates a duplicated 32-bit word left and masks it in
	// RLWNM shift, Ra, $mask, Rd or RLWNM shift, Ra, $mb, $me, Rd. Wrapping masks (mb > me)
	// leave bits set in the upper 32 bits of Rd.
	OperationRotateLeftWordAndMask = "RLWNM"

	// OperationRotateLeftWordMaskInsert rotates a 32-bit word left and inserts under a mask
	// in RLWMI $sh, Ra, $mask, Rd or RLWMI $sh, Ra, $mb, $me, Rd.
	OperationRotateLeftWordMaskInsert = "RLWMI"

	// OperationRotateLeftWordAndMaskSetCondition is OperationRotateLeftWordAndMask that also
	// updates CR0 (RLWNMCC).
	OperationRotateLeftWordAndMaskSetCondition = "RLWNMCC"

	// OperationRotateLeftWordMaskInsertSetCondition is OperationRotateLeftWordMaskInsert
	// that also updates CR0 (RLWMICC).
	OperationRotateLeftWordMaskInsertSetCondition = "RLWMICC"

	// OperationSignExtend8Bits sign-extends the low 8 bits of Ra into Rd (EXTSB).
	OperationSignExtend8Bits = "EXTSB"

	// OperationSignExtend16Bits sign-extends the low 16 bits of Ra into Rd (EXTSH).
	OperationSignExtend16Bits = "EXTSH"

	// OperationSignExtend32Bits sign-extends the low 32 bits of Ra into Rd (EXTSW).
	OperationSignExtend32Bits = "EXTSW"

	// OperationCountLeadingZeros64Bits counts leading zero bits of a 64-bit register
	// (CNTLZD).
	OperationCountLeadingZeros64Bits = "CNTLZD"

	// OperationCountLeadingZeros32Bits counts leading zero bits of the low 32 bits (CNTLZW).
	OperationCountLeadingZeros32Bits = "CNTLZW"

	// OperationCountTrailingZeros64Bits counts trailing zero bits of a 64-bit register
	// (CNTTZD, POWER9).
	OperationCountTrailingZeros64Bits = "CNTTZD"

	// OperationCountTrailingZeros32Bits counts trailing zero bits of the low 32 bits
	// (CNTTZW, POWER9).
	OperationCountTrailingZeros32Bits = "CNTTZW"

	// OperationCountTrailingZeros64BitsSetCondition counts trailing zero bits of a 64-bit
	// register and updates CR0 (CNTTZDCC, POWER9).
	OperationCountTrailingZeros64BitsSetCondition = "CNTTZDCC"

	// OperationCountTrailingZeros32BitsSetCondition counts trailing zero bits of the low 32
	// bits and updates CR0 (CNTTZWCC, POWER9).
	OperationCountTrailingZeros32BitsSetCondition = "CNTTZWCC"

	// OperationPopulationCount64Bits counts set bits in a 64-bit register (POPCNTD).
	OperationPopulationCount64Bits = "POPCNTD"

	// OperationPopulationCount32Bits counts set bits in each 32-bit word (POPCNTW).
	OperationPopulationCount32Bits = "POPCNTW"

	// OperationPopulationCountBytes counts set bits in each byte lane (POPCNTB).
	OperationPopulationCountBytes = "POPCNTB"

	// OperationIntegerSelect selects Ra when the condition bit is set and Rb otherwise in
	// ISEL $crbit, Ra, Rb, Rd. R0 in the Ra position supplies literal zero.
	OperationIntegerSelect = "ISEL"

	// OperationCompare64Bits performs a signed 64-bit comparison. In Go Plan 9 syntax, CMP
	// Ra, Rb compares Ra against Rb (left vs right, opposite of arm64).
	OperationCompare64Bits = "CMP"

	// OperationCompareUnsigned64Bits performs an unsigned 64-bit comparison. In Go Plan 9
	// syntax, CMPU Ra, Rb compares Ra against Rb (left vs right) and branches with BLT/BGT.
	OperationCompareUnsigned64Bits = "CMPU"

	// OperationCompare32Bits compares Ra with Rb as a signed 32-bit integers in CMPW Ra, Rb.
	OperationCompare32Bits = "CMPW"

	// OperationCompareUnsigned32Bits compares Ra with Rb as an unsigned 32-bit integers in
	// CMPWU Ra, Rb.
	OperationCompareUnsigned32Bits = "CMPWU"

	// OperationCompareEqualBytes sets the EQ bit of a condition register field when the low
	// byte of Ra equals any byte of Rb on POWER9 using CMPEQB Ra, Rb, CRn.
	OperationCompareEqualBytes = "CMPEQB"

	// OperationSetBoolean sets Rd to -1, 1 or 0 from the LT and GT bits of a condition
	// register field on POWER9 using SETB CRn, Rd.
	OperationSetBoolean = "SETB"

	// OperationDeliverRandomNumber writes a hardware random number to Rd (DARN, POWER9).
	// DARN $1, Rd delivers a conditioned 64-bit value.
	OperationDeliverRandomNumber = "DARN"

	// OperationTrapWord traps when a 32-bit comparison of Ra and Rb satisfies the TO
	// condition mask using TW $to, Ra, Rb.
	OperationTrapWord = "TW"

	// OperationTrapDoubleword traps when a 64-bit comparison of Ra and Rb satisfies the TO
	// condition mask using TD $to, Ra, Rb.
	OperationTrapDoubleword = "TD"

	// OperationBranch branches unconditionally to a label or indirect target such as (CTR)
	// (BR).
	OperationBranch = "BR"

	// OperationBranchLink branches and saves the return address in LR (BL).
	OperationBranchLink = "BL"

	// OperationCall calls a Go function symbol (CALL).
	OperationCall = "CALL"

	// OperationReturn returns from the current function (RET).
	OperationReturn = "RET"

	// OperationBranchIfEqual branches when CR EQ is set (BEQ).
	OperationBranchIfEqual = "BEQ"

	// OperationBranchIfNotEqual branches when CR EQ is clear (BNE).
	OperationBranchIfNotEqual = "BNE"

	// OperationBranchIfLess branches when CR LT is set (BLT).
	OperationBranchIfLess = "BLT"

	// OperationBranchIfLessOrEqual branches when CR GT is clear (BLE). After FCMPU this also
	// branches on NaN.
	OperationBranchIfLessOrEqual = "BLE"

	// OperationBranchIfGreater branches when CR GT is set (BGT).
	OperationBranchIfGreater = "BGT"

	// OperationBranchIfGreaterOrEqual branches when CR LT is clear (BGE). After FCMPU this
	// also branches on NaN.
	OperationBranchIfGreaterOrEqual = "BGE"

	// OperationBranchIfOverflow branches when CR SO/FU (overflow or unordered) is set (BVS).
	OperationBranchIfOverflow = "BVS"

	// OperationBranchIfNoOverflow branches when CR SO/FU (overflow or unordered) is clear
	// (BVC).
	OperationBranchIfNoOverflow = "BVC"

	// OperationBranchConditional emits a general conditional branch in BC $bo, $bi, label.
	OperationBranchConditional = "BC"

	// OperationBranchDecrementNotZero decrements CTR and branches if non-zero (BDNZ).
	OperationBranchDecrementNotZero = "BDNZ"

	// OperationFloatCompareUnordered compares two float64 values. In Go Plan 9 syntax, FCMPU
	// Fa, Fb compares Fa against Fb (left vs right).
	OperationFloatCompareUnordered = "FCMPU"

	// OperationFloatAdd64Bits adds two float64 registers. FADD Fb, Fa, Fd computes Fa + Fb.
	OperationFloatAdd64Bits = "FADD"

	// OperationFloatSubtract64Bits subtracts two float64 registers. In Go Plan 9 syntax,
	// FSUB Fb, Fa, Fd computes Fd = Fa - Fb (second source minus first source).
	OperationFloatSubtract64Bits = "FSUB"

	// OperationFloatMultiply64Bits multiplies two float64 registers (FMUL).
	OperationFloatMultiply64Bits = "FMUL"

	// OperationFloatDivide64Bits divides two float64 registers. In Go Plan 9 syntax, FDIV
	// Fb, Fa, Fd computes Fd = Fa / Fb (second source divided by first source).
	OperationFloatDivide64Bits = "FDIV"

	// OperationFloatSquareRoot64Bits computes sqrt(Fa) into Fd (FSQRT).
	OperationFloatSquareRoot64Bits = "FSQRT"

	// OperationFloatMultiplyAdd64Bits computes a fused multiply-add. In Go Plan 9 syntax,
	// FMADD Fa, Fb, Fc, Fd computes Fd = Fa*Fc + Fb (the middle source is the addend).
	OperationFloatMultiplyAdd64Bits = "FMADD"

	// OperationFloatMultiplySubtract64Bits computes a fused multiply-subtract. In Go Plan 9
	// syntax, FMSUB Fa, Fb, Fc, Fd computes Fd = Fa*Fc - Fb.
	OperationFloatMultiplySubtract64Bits = "FMSUB"

	// OperationFloatNegatedMultiplyAdd64Bits computes Fd = -(Fa*Fc + Fb) (FNMADD).
	OperationFloatNegatedMultiplyAdd64Bits = "FNMADD"

	// OperationFloatNegatedMultiplySubtract64Bits computes Fd = -(Fa*Fc - Fb) (FNMSUB).
	OperationFloatNegatedMultiplySubtract64Bits = "FNMSUB"

	// OperationFloatAdd32Bits adds two float32 registers (FADDS).
	OperationFloatAdd32Bits = "FADDS"

	// OperationFloatSubtract32Bits subtracts two float32 registers. FSUBS Fb, Fa, Fd
	// computes Fd = Fa - Fb.
	OperationFloatSubtract32Bits = "FSUBS"

	// OperationFloatMultiply32Bits multiplies two float32 registers (FMULS).
	OperationFloatMultiply32Bits = "FMULS"

	// OperationFloatDivide32Bits divides two float32 registers. FDIVS Fb, Fa, Fd computes Fd
	// = Fa / Fb.
	OperationFloatDivide32Bits = "FDIVS"

	// OperationFloatSquareRoot32Bits computes single-precision sqrt(Fa) (FSQRTS).
	OperationFloatSquareRoot32Bits = "FSQRTS"

	// OperationFloatMultiplyAdd32Bits computes single-precision Fd = Fa*Fc + Fb (FMADDS).
	OperationFloatMultiplyAdd32Bits = "FMADDS"

	// OperationFloatAbsolute computes |Fa| into Fd (FABS).
	OperationFloatAbsolute = "FABS"

	// OperationFloatNegate computes -Fa into Fd (FNEG).
	OperationFloatNegate = "FNEG"

	// OperationFloatCopySign copies the sign of Fa onto the magnitude of Fb. In Go Plan 9
	// syntax, FCPSGN Fb, Fa, Fd takes magnitude first and sign second.
	OperationFloatCopySign = "FCPSGN"

	// OperationFloatRoundToSingle rounds a float64 to float32 precision (FRSP).
	OperationFloatRoundToSingle = "FRSP"

	// OperationFloatRoundToIntegerNearest rounds a float64 to the nearest integer (FRIN).
	OperationFloatRoundToIntegerNearest = "FRIN"

	// OperationFloatRoundToIntegerZero truncates a float64 toward zero (FRIZ).
	OperationFloatRoundToIntegerZero = "FRIZ"

	// OperationFloatRoundToIntegerPlus rounds a float64 toward positive infinity (FRIP).
	OperationFloatRoundToIntegerPlus = "FRIP"

	// OperationFloatRoundToIntegerMinus rounds a float64 toward negative infinity (FRIM).
	OperationFloatRoundToIntegerMinus = "FRIM"

	// OperationFloatConvertToSignedInt64Zero converts float64 to int64 toward zero (FCTIDZ).
	OperationFloatConvertToSignedInt64Zero = "FCTIDZ"

	// OperationFloatConvertFromSignedInt64 converts int64 bits in an FP register to float64
	// (FCFID).
	OperationFloatConvertFromSignedInt64 = "FCFID"

	// OperationFloatConvertFromUnsignedInt64 converts uint64 bits in an FP register to
	// float64 (FCFIDU).
	OperationFloatConvertFromUnsignedInt64 = "FCFIDU"

	// OperationVectorLoadDoubleword2X loads two 64-bit elements into a VSX register
	// (LXVD2X).
	//
	// On little-endian targets, the two 64-bit halves are swapped in register order unless
	// followed by XXPERMDI $2. Only V and VS registers are valid.
	OperationVectorLoadDoubleword2X = "LXVD2X"

	// OperationVectorStoreDoubleword2X stores two 64-bit elements from a VSX register
	// (STXVD2X). Only V and VS registers are valid.
	OperationVectorStoreDoubleword2X = "STXVD2X"

	// OperationVectorLoadWord4X loads four 32-bit elements into a VSX register (LXVW4X).
	// Only V and VS registers are valid.
	OperationVectorLoadWord4X = "LXVW4X"

	// OperationVectorStoreWord4X stores four 32-bit elements from a VSX register (STXVW4X).
	// Only V and VS registers are valid.
	OperationVectorStoreWord4X = "STXVW4X"

	// OperationVectorLoadSplatDoublewordX loads a 64-bit element and splats it across both
	// doubleword lanes (LXVDSX).
	OperationVectorLoadSplatDoublewordX = "LXVDSX"

	// OperationVectorLoad loads 16 bytes in native lane order with a 16-byte-aligned
	// displacement (LXV, POWER9). Only V and VS registers are valid.
	OperationVectorLoad = "LXV"

	// OperationVectorStore stores 16 bytes in native lane order with a 16-byte-aligned
	// displacement (STXV, POWER9). Only V and VS registers are valid.
	OperationVectorStore = "STXV"

	// OperationVectorLoadIndexed loads 16 bytes in native lane order from Rbase+Rindex
	// (LXVX, POWER9).
	//
	// In Go Plan 9 syntax it takes separate register operands, LXVX Rbase, Rindex, Xt,
	// rather than (Rbase)(Rindex). Only V and VS registers are valid.
	OperationVectorLoadIndexed = "LXVX"

	// OperationVectorStoreIndexed stores 16 bytes in native lane order to Rbase+Rindex
	// (STXVX, POWER9).
	//
	// In Go Plan 9 syntax it takes separate register operands, STXVX Xs, Rbase, Rindex,
	// rather than (Rbase)(Rindex). Only V and VS registers are valid.
	OperationVectorStoreIndexed = "STXVX"

	// OperationVectorLoadLeft loads a variable byte length into a vector register (LXVL,
	// POWER9).
	OperationVectorLoadLeft = "LXVL"

	// OperationVectorStoreLeft stores a variable byte length from a vector register (STXVL,
	// POWER9).
	OperationVectorStoreLeft = "STXVL"

	// OperationVectorLoadByte16X loads 16 bytes in big-endian element order (LXVB16X,
	// POWER9).
	OperationVectorLoadByte16X = "LXVB16X"

	// OperationVectorStoreByte16X stores 16 bytes in big-endian element order (STXVB16X,
	// POWER9).
	OperationVectorStoreByte16X = "STXVB16X"

	// OperationVectorLoadHalfword8X loads eight 16-bit elements in big-endian element order
	// (LXVH8X, POWER9).
	OperationVectorLoadHalfword8X = "LXVH8X"

	// OperationVectorStoreHalfword8X stores eight 16-bit elements in big-endian element
	// order (STXVH8X, POWER9).
	OperationVectorStoreHalfword8X = "STXVH8X"

	// OperationVectorLoadLeftJustifiedWithLength loads a variable byte length into the left
	// of a vector register on POWER9 using LXVLL Rbase, Rlength, Xt.
	OperationVectorLoadLeftJustifiedWithLength = "LXVLL"

	// OperationVectorStoreLeftJustifiedWithLength stores a variable byte length from the
	// left of a vector register on POWER9 using STXVLL Xs, Rbase, Rlength.
	OperationVectorStoreLeftJustifiedWithLength = "STXVLL"

	// OperationVectorLoadPair loads 32 bytes into an even-numbered VS0-VS62 register pair
	// with a 16-byte-aligned displacement (LXVP, POWER10). Go rejects V* and F* spellings.
	OperationVectorLoadPair = "LXVP"

	// OperationVectorStorePair stores 32 bytes from an even-numbered VS0-VS62 register pair
	// with a 16-byte-aligned displacement (STXVP, POWER10). Go rejects V* and F* spellings.
	OperationVectorStorePair = "STXVP"

	// OperationMoveToVectorScalarDoubleword copies a GPR into the upper doubleword of a VSX
	// register (MTVSRD).
	OperationMoveToVectorScalarDoubleword = "MTVSRD"

	// OperationMoveFromVectorScalarDoubleword copies the upper doubleword of a VSX register
	// into a GPR (MFVSRD).
	OperationMoveFromVectorScalarDoubleword = "MFVSRD"

	// OperationMoveToVectorScalarDoublewords copies two GPRs into a VSX register (MTVSRDD,
	// POWER9).
	OperationMoveToVectorScalarDoublewords = "MTVSRDD"

	// OperationMoveFromVectorScalarLowDoubleword copies the lower doubleword of a VSX
	// register into a GPR (MFVSRLD, POWER9).
	OperationMoveFromVectorScalarLowDoubleword = "MFVSRLD"

	// OperationMoveToVectorScalarWordSplat splats the low 32 bits of a GPR across a VSX
	// register (MTVSRWS, POWER9).
	OperationMoveToVectorScalarWordSplat = "MTVSRWS"

	// OperationMoveFromVectorRegisterDoubleword copies the upper doubleword of a VMX
	// register into a GPR (MFVRD).
	OperationMoveFromVectorRegisterDoubleword = "MFVRD"

	// OperationMoveToVectorRegisterDoubleword copies a GPR into the upper doubleword of a
	// VMX register (MTVRD).
	OperationMoveToVectorRegisterDoubleword = "MTVRD"

	// OperationVectorScalarPermuteDoublewordImmediate permutes doubleword halves of two VSX
	// registers in XXPERMDI Xa, Xb, $dm, Xt. Only V and VS registers are valid.
	OperationVectorScalarPermuteDoublewordImmediate = "XXPERMDI"

	// OperationVectorScalarSelect selects bits per lane. XXSEL Xa, Xb, Xc, Xt computes (Xa &
	// ~Xc) | (Xb & Xc).
	OperationVectorScalarSelect = "XXSEL"

	// OperationVectorScalarShiftLeftDoubleImmediate shifts concatenated VSX registers left
	// by 32-bit words in XXSLDWI Xa, Xb, $shw, Xt.
	OperationVectorScalarShiftLeftDoubleImmediate = "XXSLDWI"

	// OperationVectorScalarLogicalAnd computes bitwise AND of two VSX registers (XXLAND).
	OperationVectorScalarLogicalAnd = "XXLAND"

	// OperationVectorScalarLogicalAndComplement computes Xa &^ Xb on two VSX registers
	// (XXLANDC).
	OperationVectorScalarLogicalAndComplement = "XXLANDC"

	// OperationVectorScalarLogicalOr computes bitwise OR of two VSX registers (XXLOR).
	OperationVectorScalarLogicalOr = "XXLOR"

	// OperationVectorScalarLogicalExclusiveOr computes bitwise XOR of two VSX registers
	// (XXLXOR).
	OperationVectorScalarLogicalExclusiveOr = "XXLXOR"

	// OperationVectorScalarLogicalNor computes bitwise NOR of two VSX registers (XXLNOR).
	OperationVectorScalarLogicalNor = "XXLNOR"

	// OperationVectorScalarSplatWord splats a 32-bit word from a VSX register in XXSPLTW Xb,
	// $uim, Xt.
	OperationVectorScalarSplatWord = "XXSPLTW"

	// OperationVectorScalarSplatImmediateWord splats a 32-bit immediate into a VSX register
	// (XXSPLTIW, POWER10).
	OperationVectorScalarSplatImmediateWord = "XXSPLTIW"

	// OperationVectorScalarSplatImmediateByte splats an 8-bit immediate across 16 bytes of a
	// VSX register on POWER9 using XXSPLTIB $imm, Xt with imm in [0, 255].
	OperationVectorScalarSplatImmediateByte = "XXSPLTIB"

	// OperationVectorScalarPermute permutes bytes from Xa||Xt using indices in Xb on POWER9
	// using XXPERM Xa, Xb, Xt.
	OperationVectorScalarPermute = "XXPERM"

	// OperationVectorScalarByteReverseQuadword reverses all 16 bytes of a VSX register
	// (XXBRQ, POWER9).
	OperationVectorScalarByteReverseQuadword = "XXBRQ"

	// OperationVectorScalarByteReverseDoubleword reverses the bytes within each doubleword
	// of a VSX register (XXBRD, POWER9).
	OperationVectorScalarByteReverseDoubleword = "XXBRD"

	// OperationVectorScalarByteReverseWord reverses the bytes within each word of a VSX
	// register (XXBRW, POWER9).
	OperationVectorScalarByteReverseWord = "XXBRW"

	// OperationVectorScalarByteReverseHalfword reverses the bytes within each halfword of a
	// VSX register (XXBRH, POWER9).
	OperationVectorScalarByteReverseHalfword = "XXBRH"

	// OperationVectorPermute permutes bytes from Va||Vb using indices from Vc.
	//
	// Write VPERM Va, Vb, Vc, Vt. Use V0 through V31.
	OperationVectorPermute = "VPERM"

	// OperationVectorPermuteRight permutes bytes from Va||Vb using right-to-left indices on
	// POWER9. VPERMR accepts only V0 through V31.
	OperationVectorPermuteRight = "VPERMR"

	// OperationVectorPermuteExclusiveOr performs a 256-bit byte permute and XOR (VPERMXOR).
	OperationVectorPermuteExclusiveOr = "VPERMXOR"

	// OperationVectorSelect computes (Va & ~Vc) | (Vb & Vc) in VSEL Va, Vb, Vc, Vt. Use V0
	// through V31.
	OperationVectorSelect = "VSEL"

	// OperationVectorShiftLeftDoubleOctetImmediate shifts Va||Vb left by immediate bytes in
	// VSLDOI $shb, Va, Vb, Vt. Use V0 through V31.
	OperationVectorShiftLeftDoubleOctetImmediate = "VSLDOI"

	// OperationVectorAnd computes bitwise AND on VMX registers (VAND).
	OperationVectorAnd = "VAND"

	// OperationVectorAndNot computes Va &^ Vb on VMX registers (VANDC, left op right).
	OperationVectorAndNot = "VANDC"

	// OperationVectorOr computes bitwise OR on VMX registers (VOR).
	OperationVectorOr = "VOR"

	// OperationVectorExclusiveOr computes bitwise XOR on VMX registers (VXOR).
	OperationVectorExclusiveOr = "VXOR"

	// OperationVectorNor computes bitwise NOR on VMX registers (VNOR).
	OperationVectorNor = "VNOR"

	// OperationVectorAddByte adds 16 byte lanes modulo 256 (VADDUBM).
	OperationVectorAddByte = "VADDUBM"

	// OperationVectorAddHalfword adds 8 halfword lanes modulo 65536 (VADDUHM).
	OperationVectorAddHalfword = "VADDUHM"

	// OperationVectorAddWord adds 4 word lanes modulo 2^32 (VADDUWM).
	OperationVectorAddWord = "VADDUWM"

	// OperationVectorAddDoubleword adds 2 doubleword lanes modulo 2^64 (VADDUDM).
	OperationVectorAddDoubleword = "VADDUDM"

	// OperationVectorSubtractByte subtracts 16 byte lanes. In Go Plan 9 syntax, VSUBUBM Va,
	// Vb, Vt computes Vt = Va - Vb (left minus right, opposite of scalar SUB).
	OperationVectorSubtractByte = "VSUBUBM"

	// OperationVectorSubtractHalfword subtracts 8 halfword lanes. VSUBUHM Va, Vb, Vt
	// computes Vt = Va - Vb.
	OperationVectorSubtractHalfword = "VSUBUHM"

	// OperationVectorSubtractWord subtracts 4 word lanes. VSUBUWM Va, Vb, Vt computes Vt =
	// Va - Vb.
	OperationVectorSubtractWord = "VSUBUWM"

	// OperationVectorSubtractDoubleword subtracts 2 doubleword lanes. VSUBUDM Va, Vb, Vt
	// computes Vt = Va - Vb.
	OperationVectorSubtractDoubleword = "VSUBUDM"

	// OperationVectorMultiplyLowWord multiplies 4 word lanes keeping the low 32 bits
	// (VMULUWM).
	OperationVectorMultiplyLowWord = "VMULUWM"

	// OperationVectorMultiplyLowDoubleword multiplies 2 doubleword lanes keeping the low 64
	// bits (VMULLD, POWER10).
	OperationVectorMultiplyLowDoubleword = "VMULLD"

	// OperationVectorCompareEqualByte compares 16 byte lanes for equality (VCMPEQUB).
	OperationVectorCompareEqualByte = "VCMPEQUB"

	// OperationVectorCompareEqualByteSetCR compares 16 byte lanes for equality and sets CR6
	// (VCMPEQUBCC).
	OperationVectorCompareEqualByteSetCR = "VCMPEQUBCC"

	// OperationVectorCompareEqualHalfword compares 8 halfword lanes for equality (VCMPEQUH).
	OperationVectorCompareEqualHalfword = "VCMPEQUH"

	// OperationVectorCompareEqualWord compares 4 word lanes for equality (VCMPEQUW).
	OperationVectorCompareEqualWord = "VCMPEQUW"

	// OperationVectorCompareEqualDoubleword compares 2 doubleword lanes for equality
	// (VCMPEQUD).
	OperationVectorCompareEqualDoubleword = "VCMPEQUD"

	// OperationVectorCompareGreaterUnsignedByte tests Va > Vb unsigned per byte (VCMPGTUB,
	// left vs right).
	OperationVectorCompareGreaterUnsignedByte = "VCMPGTUB"

	// OperationVectorCompareGreaterSignedByte tests Va > Vb signed per byte (VCMPGTSB, left
	// vs right).
	OperationVectorCompareGreaterSignedByte = "VCMPGTSB"

	// OperationVectorCompareGreaterUnsignedWord tests Va > Vb unsigned per word (VCMPGTUW,
	// left vs right).
	OperationVectorCompareGreaterUnsignedWord = "VCMPGTUW"

	// OperationVectorCompareGreaterSignedWord tests Va > Vb signed per word (VCMPGTSW, left
	// vs right).
	OperationVectorCompareGreaterSignedWord = "VCMPGTSW"

	// OperationVectorCompareGreaterUnsignedDoubleword tests Va > Vb unsigned per doubleword
	// (VCMPGTUD, left vs right).
	OperationVectorCompareGreaterUnsignedDoubleword = "VCMPGTUD"

	// OperationVectorCompareGreaterSignedDoubleword tests Va > Vb signed per doubleword
	// (VCMPGTSD, left vs right).
	OperationVectorCompareGreaterSignedDoubleword = "VCMPGTSD"

	// OperationVectorCompareNotEqualByte compares 16 byte lanes for inequality (VCMPNEB,
	// POWER9).
	OperationVectorCompareNotEqualByte = "VCMPNEB"

	// OperationVectorCompareNotEqualByteSetCR compares 16 byte lanes for inequality and sets
	// CR6 (VCMPNEBCC, POWER9).
	OperationVectorCompareNotEqualByteSetCR = "VCMPNEBCC"

	// OperationVectorCompareNotEqualHalfword compares 8 halfword lanes for inequality
	// (VCMPNEH, POWER9).
	OperationVectorCompareNotEqualHalfword = "VCMPNEH"

	// OperationVectorCompareNotEqualHalfwordSetCR compares 8 halfword lanes for inequality
	// and sets CR6 (VCMPNEHCC, POWER9).
	OperationVectorCompareNotEqualHalfwordSetCR = "VCMPNEHCC"

	// OperationVectorCompareNotEqualWord compares 4 word lanes for inequality (VCMPNEW,
	// POWER9).
	OperationVectorCompareNotEqualWord = "VCMPNEW"

	// OperationVectorCompareNotEqualWordSetCR compares 4 word lanes for inequality and sets
	// CR6 (VCMPNEWCC, POWER9).
	OperationVectorCompareNotEqualWordSetCR = "VCMPNEWCC"

	// OperationVectorCompareNotEqualOrZeroByte marks byte lanes that differ or where either
	// input is zero (VCMPNEZB, POWER9).
	OperationVectorCompareNotEqualOrZeroByte = "VCMPNEZB"

	// OperationVectorCompareNotEqualOrZeroByteSetCR is
	// OperationVectorCompareNotEqualOrZeroByte that also sets CR6 (VCMPNEZBCC, POWER9).
	OperationVectorCompareNotEqualOrZeroByteSetCR = "VCMPNEZBCC"

	// OperationVectorShiftLeftByte shifts 16 byte lanes left. VSLB Va, Vb, Vt shifts Va by
	// counts in Vb.
	OperationVectorShiftLeftByte = "VSLB"

	// OperationVectorShiftRightByte shifts 16 byte lanes right logically in VSRB Va, Vb, Vt.
	OperationVectorShiftRightByte = "VSRB"

	// OperationVectorShiftLeftWord shifts 4 word lanes left in VSLW Va, Vb, Vt.
	OperationVectorShiftLeftWord = "VSLW"

	// OperationVectorShiftRightWord shifts 4 word lanes right logically in VSRW Va, Vb, Vt.
	OperationVectorShiftRightWord = "VSRW"

	// OperationVectorShiftLeftDoubleword shifts 2 doubleword lanes left in VSLD Va, Vb, Vt.
	OperationVectorShiftLeftDoubleword = "VSLD"

	// OperationVectorShiftRightDoubleword shifts 2 doubleword lanes right logically in VSRD
	// Va, Vb, Vt.
	OperationVectorShiftRightDoubleword = "VSRD"

	// OperationVectorSplatImmediateByte splats a 5-bit signed immediate across 16 bytes
	// (VSPLTISB).
	OperationVectorSplatImmediateByte = "VSPLTISB"

	// OperationVectorSplatImmediateHalfword splats a 5-bit signed immediate across 8
	// halfwords (VSPLTISH).
	OperationVectorSplatImmediateHalfword = "VSPLTISH"

	// OperationVectorSplatImmediateWord splats a 5-bit signed immediate across 4 words
	// (VSPLTISW).
	OperationVectorSplatImmediateWord = "VSPLTISW"

	// OperationVectorSplatByte splats one byte element across 16 lanes in VSPLTB $uim, Vb,
	// Vt.
	OperationVectorSplatByte = "VSPLTB"

	// OperationVectorSplatHalfword splats one halfword element across 8 lanes in VSPLTH
	// $uim, Vb, Vt.
	OperationVectorSplatHalfword = "VSPLTH"

	// OperationVectorSplatWord splats one word element across 4 lanes in VSPLTW $uim, Vb,
	// Vt.
	OperationVectorSplatWord = "VSPLTW"

	// OperationVectorBitPermuteQuadword gathers 16 selected bits from Va using bit indices
	// in Vb (VBPERMQ).
	OperationVectorBitPermuteQuadword = "VBPERMQ"

	// OperationVectorBitPermuteDoubleword gathers 8 selected bits from each doubleword of Va
	// using bit indices in Vb (VBPERMD, POWER9).
	OperationVectorBitPermuteDoubleword = "VBPERMD"

	// OperationVectorPopulationCountByte counts set bits per byte lane (VPOPCNTB).
	OperationVectorPopulationCountByte = "VPOPCNTB"

	// OperationVectorPopulationCountDoubleword counts set bits per doubleword lane
	// (VPOPCNTD).
	OperationVectorPopulationCountDoubleword = "VPOPCNTD"

	// OperationVectorCountLeadingZerosByte counts leading zero bits per byte lane (VCLZB).
	OperationVectorCountLeadingZerosByte = "VCLZB"

	// OperationVectorCountLeadingZerosDoubleword counts leading zero bits per doubleword
	// lane (VCLZD).
	OperationVectorCountLeadingZerosDoubleword = "VCLZD"

	// OperationVectorCountLeadingZeroLeastSignificantBitsByte counts leading bytes whose
	// least significant bit is zero (VCLZLSBB, POWER9).
	OperationVectorCountLeadingZeroLeastSignificantBitsByte = "VCLZLSBB"

	// OperationVectorCountTrailingZeroLeastSignificantBitsByte counts trailing bytes whose
	// least significant bit is zero (VCTZLSBB, POWER9).
	OperationVectorCountTrailingZeroLeastSignificantBitsByte = "VCTZLSBB"

	// OperationVectorMergeEvenWord interleaves even-numbered 32-bit words of Va and Vb
	// (VMRGEW).
	OperationVectorMergeEvenWord = "VMRGEW"

	// OperationVectorMergeOddWord interleaves odd-numbered 32-bit words of Va and Vb
	// (VMRGOW).
	OperationVectorMergeOddWord = "VMRGOW"
)
