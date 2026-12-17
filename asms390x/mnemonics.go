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

package asms390x

const (
	// DirectiveData defines static read-only data bytes at a symbol offset.
	DirectiveData = "DATA"

	// DirectiveGlobal declares a global or file-local symbol and its size.
	DirectiveGlobal = "GLOBL"

	// DirectiveWord emits a raw 32-bit big-endian word into the instruction stream.
	DirectiveWord = "WORD"

	// DirectiveByte emits a raw 8-bit byte into the instruction stream.
	DirectiveByte = "BYTE"

	// OperationMove64Bits moves a 64-bit doubleword between registers or memory (MOVD).
	OperationMove64Bits = "MOVD"

	// OperationMoveSigned32Bits moves a 32-bit word with sign extension on loads (MOVW).
	OperationMoveSigned32Bits = "MOVW"

	// OperationMoveUnsigned32Bits moves a 32-bit word with zero extension on loads (MOVWZ).
	OperationMoveUnsigned32Bits = "MOVWZ"

	// OperationMoveSigned16Bits moves a 16-bit halfword with sign extension on loads (MOVH).
	OperationMoveSigned16Bits = "MOVH"

	// OperationMoveUnsigned16Bits moves a 16-bit halfword with zero extension on loads
	// (MOVHZ).
	OperationMoveUnsigned16Bits = "MOVHZ"

	// OperationMoveSigned8Bits moves an 8-bit byte with sign extension on loads (MOVB).
	OperationMoveSigned8Bits = "MOVB"

	// OperationMoveUnsigned8Bits moves an 8-bit byte with zero extension on loads (MOVBZ).
	OperationMoveUnsigned8Bits = "MOVBZ"

	// OperationMove64BitsByteReversed performs a byte-reversed 64-bit load, store or
	// register-to-register swap (MOVDBR / LRVG / STRVG / LRVGR).
	OperationMove64BitsByteReversed = "MOVDBR"

	// OperationMove32BitsByteReversed reverses four bytes on loads, stores and register
	// moves with MOVWBR.
	//
	// LRV and LRVR preserve the upper 32 bits. Follow with MOVWZ for zero extension or MOVW
	// for sign extension.
	OperationMove32BitsByteReversed = "MOVWBR"

	// OperationMove16BitsByteReversed performs a byte-reversed 16-bit memory load or store
	// (MOVHBR / LRVH / STRVH).
	//
	// Register-to-register MOVHBR is invalid. A load leaves the upper 48 bits of the
	// destination GPR unchanged. Use MOVHZ for zero extension or MOVH for sign extension.
	OperationMove16BitsByteReversed = "MOVHBR"

	// OperationLoadAddressRelativeLong computes a PC-relative symbol address (LARL). Offset
	// must be even.
	OperationLoadAddressRelativeLong = "LARL"

	// OperationLoadAddress computes a base plus 12-bit unsigned displacement address into a
	// register without accessing memory in LA d(Rb), Rd.
	OperationLoadAddress = "LA"

	// OperationLoadAddressLongDisplacement computes a base plus 20-bit signed displacement
	// address into a register without accessing memory in LAY d(Rb), Rd.
	OperationLoadAddressLongDisplacement = "LAY"

	// OperationLoadOnCondition64Bits conditionally copies Rs into Rd in LOCGR $mask, Rs, Rd.
	OperationLoadOnCondition64Bits = "LOCGR"

	// OperationLoadMultiple64Bits loads consecutive 64-bit registers from memory, wrapping
	// from R15 to R0 in LMG d(Rb), Rfirst, Rlast.
	OperationLoadMultiple64Bits = "LMG"

	// OperationLoadMultiple32Bits loads the low 32 bits of consecutive registers from
	// memory, wrapping from R15 to R0 in LMY d(Rb), Rfirst, Rlast.
	OperationLoadMultiple32Bits = "LMY"

	// OperationCompareAndSwap32Bits compares Rold with a 32-bit memory word and stores Rnew
	// when equal, otherwise loading the word into Rold in CS Rold, Rnew, d(Rb).
	OperationCompareAndSwap32Bits = "CS"

	// OperationCompareAndSwap64Bits compares Rold with a 64-bit memory doubleword and stores
	// Rnew when equal, otherwise loading the doubleword into Rold in CSG Rold, Rnew, d(Rb).
	OperationCompareAndSwap64Bits = "CSG"

	// OperationLoadAndAdd32Bits atomically adds Rs to a 32-bit memory word with a signed
	// overflow check and loads the original word into Rd in LAA Rs, Rd, d(Rb).
	OperationLoadAndAdd32Bits = "LAA"

	// OperationLoadAndAdd64Bits atomically adds Rs to a 64-bit memory doubleword with a
	// signed overflow check and loads the original doubleword into Rd in LAAG Rs, Rd, d(Rb).
	OperationLoadAndAdd64Bits = "LAAG"

	// OperationLoadAndAddUnsigned32Bits atomically adds Rs to a 32-bit memory word and loads
	// the original word into Rd in LAAL Rs, Rd, d(Rb).
	OperationLoadAndAddUnsigned32Bits = "LAAL"

	// OperationLoadAndAddUnsigned64Bits atomically adds Rs to a 64-bit memory doubleword and
	// loads the original doubleword into Rd in LAALG Rs, Rd, d(Rb).
	OperationLoadAndAddUnsigned64Bits = "LAALG"

	// OperationLoadAndAnd32Bits atomically ANDs Rs into a 32-bit memory word and loads the
	// original word into Rd in LAN Rs, Rd, d(Rb).
	OperationLoadAndAnd32Bits = "LAN"

	// OperationLoadAndAnd64Bits atomically ANDs Rs into a 64-bit memory doubleword and loads
	// the original doubleword into Rd in LANG Rs, Rd, d(Rb).
	OperationLoadAndAnd64Bits = "LANG"

	// OperationLoadAndOr32Bits atomically ORs Rs into a 32-bit memory word and loads the
	// original word into Rd in LAO Rs, Rd, d(Rb).
	OperationLoadAndOr32Bits = "LAO"

	// OperationLoadAndOr64Bits atomically ORs Rs into a 64-bit memory doubleword and loads
	// the original doubleword into Rd in LAOG Rs, Rd, d(Rb).
	OperationLoadAndOr64Bits = "LAOG"

	// OperationLoadAndExclusiveOr32Bits atomically XORs Rs into a 32-bit memory word and
	// loads the original word into Rd in LAX Rs, Rd, d(Rb).
	OperationLoadAndExclusiveOr32Bits = "LAX"

	// OperationLoadAndExclusiveOr64Bits atomically XORs Rs into a 64-bit memory doubleword
	// and loads the original doubleword into Rd in LAXG Rs, Rd, d(Rb).
	OperationLoadAndExclusiveOr64Bits = "LAXG"

	// OperationFloatMove64Bits moves a 64-bit floating-point value (FMOVD).
	OperationFloatMove64Bits = "FMOVD"

	// OperationFloatMove32Bits moves a 32-bit floating-point value (FMOVS).
	OperationFloatMove32Bits = "FMOVS"

	// OperationMoveFloat64ToInt64Bits moves raw 64-bit IEEE bits from FPR to GPR (LGDR).
	OperationMoveFloat64ToInt64Bits = "LGDR"

	// OperationMoveInt64BitsToFloat64 moves raw 64-bit IEEE bits from GPR to FPR (LDGR).
	OperationMoveInt64BitsToFloat64 = "LDGR"

	// OperationAdd64Bits adds 64-bit integers. ADD Rs, Rm, Rd computes Rd = Rm + Rs.
	OperationAdd64Bits = "ADD"

	// OperationAdd32Bits adds 32-bit integers (ADDW).
	OperationAdd32Bits = "ADDW"

	// OperationAddCarry64Bits adds 64-bit unsigned integers and sets carry (ADDC).
	OperationAddCarry64Bits = "ADDC"

	// OperationAddExtended64Bits adds with carry (ADDE).
	OperationAddExtended64Bits = "ADDE"

	// OperationSubtract64Bits subtracts 64-bit integers. In Go Plan 9 syntax, SUB Rs, Rm, Rd
	// computes Rd = Rm - Rs (second source minus first source).
	OperationSubtract64Bits = "SUB"

	// OperationSubtract32Bits subtracts 32-bit integers. SUBW Rs, Rm, Rd computes Rm - Rs.
	OperationSubtract32Bits = "SUBW"

	// OperationSubtractCarry64Bits subtracts and sets borrow/carry (SUBC).
	OperationSubtractCarry64Bits = "SUBC"

	// OperationSubtractExtended64Bits subtracts with borrow (SUBE).
	OperationSubtractExtended64Bits = "SUBE"

	// OperationNegate64Bits computes Rd = -Rs in NEG Rs, Rd.
	OperationNegate64Bits = "NEG"

	// OperationMultiply64Bits computes the low 64 bits of signed multiplication (MULLD).
	OperationMultiply64Bits = "MULLD"

	// OperationMultiply32Bits computes the low 32 bits of signed multiplication (MULLW).
	OperationMultiply32Bits = "MULLW"

	// OperationMultiplyHighSigned64Bits computes the high 64 bits of signed multiplication
	// (MULHD).
	//
	// The instruction clobbers R10 and R11.
	OperationMultiplyHighSigned64Bits = "MULHD"

	// OperationMultiplyHighUnsigned64Bits computes the high 64 bits of unsigned
	// multiplication (MULHDU).
	//
	// The instruction clobbers R10 and R11.
	OperationMultiplyHighUnsigned64Bits = "MULHDU"

	// OperationDivideSigned64Bits performs signed 64-bit division. DIVD Rs, Rm, Rd computes
	// Rd = Rm / Rs.
	//
	// The instruction clobbers R10 and R11.
	OperationDivideSigned64Bits = "DIVD"

	// OperationDivideUnsigned64Bits performs unsigned 64-bit division. DIVDU Rs, Rm, Rd
	// computes Rd = Rm / Rs.
	//
	// The instruction clobbers R10 and R11.
	OperationDivideUnsigned64Bits = "DIVDU"

	// OperationRemainderSigned64Bits computes signed 64-bit remainder. MODD Rs, Rm, Rd
	// computes Rd = Rm % Rs.
	//
	// The instruction clobbers R10 and R11.
	OperationRemainderSigned64Bits = "MODD"

	// OperationRemainderUnsigned64Bits computes unsigned 64-bit remainder. MODDU Rs, Rm, Rd
	// computes Rd = Rm % Rs.
	//
	// The instruction clobbers R10 and R11.
	OperationRemainderUnsigned64Bits = "MODDU"

	// OperationAnd64Bits computes bitwise AND (AND).
	OperationAnd64Bits = "AND"

	// OperationAnd32Bits computes 32-bit bitwise AND (ANDW).
	OperationAnd32Bits = "ANDW"

	// OperationOr64Bits computes bitwise OR (OR).
	OperationOr64Bits = "OR"

	// OperationOr32Bits computes 32-bit bitwise OR (ORW).
	OperationOr32Bits = "ORW"

	// OperationExclusiveOr64Bits computes bitwise XOR (XOR).
	OperationExclusiveOr64Bits = "XOR"

	// OperationExclusiveOr32Bits computes 32-bit bitwise XOR (XORW).
	OperationExclusiveOr32Bits = "XORW"

	// OperationShiftLeft64Bits shifts a 64-bit value left. SLD shift, Rs, Rd computes Rd =
	// Rs << shift.
	//
	// Do not pass R0 as a register shift count.
	OperationShiftLeft64Bits = "SLD"

	// OperationShiftRightLogical64Bits shifts a 64-bit value right logically. SRD shift, Rs,
	// Rd computes Rd = uint64(Rs) >> shift.
	OperationShiftRightLogical64Bits = "SRD"

	// OperationShiftRightArithmetic64Bits shifts a 64-bit value right arithmetically. SRAD
	// shift, Rs, Rd computes Rd = int64(Rs) >> shift.
	OperationShiftRightArithmetic64Bits = "SRAD"

	// OperationShiftLeft32Bits shifts a 32-bit value left in SLW shift, Rs, Rd.
	OperationShiftLeft32Bits = "SLW"

	// OperationShiftRightLogical32Bits shifts a 32-bit value right logically in SRW shift,
	// Rs, Rd.
	OperationShiftRightLogical32Bits = "SRW"

	// OperationShiftRightArithmetic32Bits shifts a 32-bit value right arithmetically in SRAW
	// shift, Rs, Rd.
	OperationShiftRightArithmetic32Bits = "SRAW"

	// OperationRotateLeft64Bits rotates a 64-bit value left in RLLG shift, Rs, Rd.
	OperationRotateLeft64Bits = "RLLG"

	// OperationRotateLeft32Bits rotates a 32-bit value left in RLL shift, Rs, Rd.
	OperationRotateLeft32Bits = "RLL"

	// OperationRotateThenInsertSelectedBitsZero rotates Rs left by $rot and keeps big-endian
	// bit range [$start, $end], zeroing all other bits in RISBGZ $start, $end, $rot, Rs, Rd.
	OperationRotateThenInsertSelectedBitsZero = "RISBGZ"

	// OperationFindLeftmostOne counts leading zeros in Rs and writes the count to Rd.
	//
	// FLOGR Rs, Rd clears the first set bit in the copy stored in Rd+1. Zero input gives a
	// count of 64. Use an even destination from R0 through R8.
	OperationFindLeftmostOne = "FLOGR"

	// OperationPopulationCountBytes counts set bits in each byte lane of Rs into Rd
	// (POPCNT).
	OperationPopulationCountBytes = "POPCNT"

	// OperationCompare64Bits performs a signed 64-bit comparison. In Go Plan 9 syntax, CMP
	// Ra, Rb compares Ra against Rb (left vs right, opposite of arm64).
	OperationCompare64Bits = "CMP"

	// OperationCompareUnsigned64Bits compares Ra with Rb as unsigned 64-bit integers in CMPU
	// Ra, Rb.
	OperationCompareUnsigned64Bits = "CMPU"

	// OperationCompare32Bits performs a signed 32-bit comparison in CMPW Ra, Rb.
	OperationCompare32Bits = "CMPW"

	// OperationCompareUnsigned32Bits performs an unsigned 32-bit comparison in CMPWU Ra, Rb.
	OperationCompareUnsigned32Bits = "CMPWU"

	// OperationCompareBranchEqual compares 64-bit values and branches if equal (CMPBEQ).
	// Immediate operands must be signed 8-bit [-128, 127].
	OperationCompareBranchEqual = "CMPBEQ"

	// OperationCompareBranchNotEqual compares 64-bit values and branches if not equal
	// (CMPBNE). Immediate operands must be signed 8-bit [-128, 127].
	OperationCompareBranchNotEqual = "CMPBNE"

	// OperationCompareBranchLess compares 64-bit signed values and branches if Ra < Rb
	// (CMPBLT, left vs right).
	OperationCompareBranchLess = "CMPBLT"

	// OperationCompareBranchLessOrEqual compares 64-bit signed values and branches if Ra <=
	// Rb (CMPBLE, left vs right).
	OperationCompareBranchLessOrEqual = "CMPBLE"

	// OperationCompareBranchGreater compares 64-bit signed values and branches if Ra > Rb
	// (CMPBGT, left vs right).
	OperationCompareBranchGreater = "CMPBGT"

	// OperationCompareBranchGreaterOrEqual compares 64-bit signed values and branches if Ra
	// >= Rb (CMPBGE, left vs right).
	OperationCompareBranchGreaterOrEqual = "CMPBGE"

	// OperationCompareUnsignedBranchEqual compares 64-bit unsigned values and branches if
	// equal (CMPUBEQ). Immediate operands must be unsigned 8-bit [0, 255].
	OperationCompareUnsignedBranchEqual = "CMPUBEQ"

	// OperationCompareUnsignedBranchNotEqual compares 64-bit unsigned values and branches if
	// not equal (CMPUBNE). Immediate operands must be unsigned 8-bit [0, 255].
	OperationCompareUnsignedBranchNotEqual = "CMPUBNE"

	// OperationCompareUnsignedBranchLess compares 64-bit unsigned values and branches if Ra
	// < Rb (CMPUBLT, left vs right).
	OperationCompareUnsignedBranchLess = "CMPUBLT"

	// OperationCompareUnsignedBranchLessOrEqual compares 64-bit unsigned values and branches
	// if Ra <= Rb (CMPUBLE, left vs right).
	OperationCompareUnsignedBranchLessOrEqual = "CMPUBLE"

	// OperationCompareUnsignedBranchGreater compares 64-bit unsigned values and branches if
	// Ra > Rb (CMPUBGT, left vs right).
	OperationCompareUnsignedBranchGreater = "CMPUBGT"

	// OperationCompareUnsignedBranchGreaterOrEqual compares 64-bit unsigned values and
	// branches if Ra >= Rb (CMPUBGE, left vs right).
	OperationCompareUnsignedBranchGreaterOrEqual = "CMPUBGE"

	// OperationCompareImmediateBranch64Bits compares a 64-bit register with a signed 8-bit
	// immediate and branches when the 4-bit mask matches in CGIJ $mask, Ra, $imm, label.
	OperationCompareImmediateBranch64Bits = "CGIJ"

	// OperationCompareImmediateBranch32Bits compares a 32-bit register with a signed 8-bit
	// immediate and branches when the 4-bit mask matches in CIJ $mask, Ra, $imm, label.
	OperationCompareImmediateBranch32Bits = "CIJ"

	// OperationCompareUnsignedImmediateBranch64Bits compares a 64-bit register with an
	// unsigned 8-bit immediate and branches when the 4-bit mask matches in CLGIJ $mask, Ra,
	// $imm, label.
	OperationCompareUnsignedImmediateBranch64Bits = "CLGIJ"

	// OperationCompareUnsignedImmediateBranch32Bits compares a 32-bit register with an
	// unsigned 8-bit immediate and branches when the 4-bit mask matches in CLIJ $mask, Ra,
	// $imm, label.
	OperationCompareUnsignedImmediateBranch32Bits = "CLIJ"

	// OperationBranchOnCount32Bits decrements the low 32 bits of a register and branches
	// while the result is non-zero in BRCT Rc, label.
	OperationBranchOnCount32Bits = "BRCT"

	// OperationBranchOnCount64Bits decrements a 64-bit register and branches while the
	// result is non-zero in BRCTG Rc, label.
	OperationBranchOnCount64Bits = "BRCTG"

	// OperationBranch branches unconditionally to a label or indirect register (BR). Never
	// pass (R0), which hardware executes as a no-op.
	OperationBranch = "BR"

	// OperationJump branches unconditionally to a label (JMP), the portable spelling of BR.
	OperationJump = "JMP"

	// OperationBranchLink branches and saves the return address in LR (BL).
	OperationBranchLink = "BL"

	// OperationCall calls a Go function symbol (CALL).
	OperationCall = "CALL"

	// OperationReturn returns from the current function (RET).
	OperationReturn = "RET"

	// OperationBranchRelativeOnCondition emits a conditional relative branch with a 4-bit
	// condition-code mask in BRC $mask, label. Use BRC $14, label to branch when ordered
	// (not NaN) instead of BVC.
	OperationBranchRelativeOnCondition = "BRC"

	// OperationBranchIfEqual branches on CC == 0 (BEQ).
	OperationBranchIfEqual = "BEQ"

	// OperationBranchIfNotEqual branches on CC != 0 (BNE).
	OperationBranchIfNotEqual = "BNE"

	// OperationBranchIfLess branches on CC == 1 (BLT).
	OperationBranchIfLess = "BLT"

	// OperationBranchIfLessOrEqual branches on CC == 0 or 1 (BLE).
	OperationBranchIfLessOrEqual = "BLE"

	// OperationBranchIfGreater branches on CC == 2 (BGT).
	OperationBranchIfGreater = "BGT"

	// OperationBranchIfGreaterOrEqual branches on CC == 0 or 2 (BGE).
	OperationBranchIfGreaterOrEqual = "BGE"

	// OperationBranchIfLessOrUnordered branches on CC == 1 or CC == 3, less than or
	// unordered NaN (BLTU). Unsigned CMPU/CMPWU comparisons branch with BLT, not BLTU.
	OperationBranchIfLessOrUnordered = "BLTU"

	// OperationBranchIfLessOrEqualOrUnordered branches on CC == 0, 1 or 3, less or equal or
	// unordered NaN (BLEU). Unsigned CMPU/CMPWU comparisons branch with BLE, not BLEU.
	OperationBranchIfLessOrEqualOrUnordered = "BLEU"

	// OperationBranchIfOverflow branches on CC == 3, overflow or unordered NaN (BVS).
	OperationBranchIfOverflow = "BVS"

	// OperationFloatCompareUnordered compares two float64 values in FCMPU Fa, Fb.
	OperationFloatCompareUnordered = "FCMPU"

	// OperationFloatCompareOrdered compares two float64 values and signals on any NaN
	// operand in FCMPO Fa, Fb.
	OperationFloatCompareOrdered = "FCMPO"

	// OperationFloatAdd64Bits adds float64 values (FADD).
	OperationFloatAdd64Bits = "FADD"

	// OperationFloatSubtract64Bits subtracts float64 values. FSUB Fs, Fd computes Fd - Fs.
	OperationFloatSubtract64Bits = "FSUB"

	// OperationFloatMultiply64Bits multiplies float64 values (FMUL).
	OperationFloatMultiply64Bits = "FMUL"

	// OperationFloatDivide64Bits divides float64 values. FDIV Fs, Fd computes Fd / Fs.
	OperationFloatDivide64Bits = "FDIV"

	// OperationFloatSquareRoot64Bits computes sqrt(Fs) into Fd (FSQRT).
	OperationFloatSquareRoot64Bits = "FSQRT"

	// OperationFloatAdd32Bits adds float32 values (FADDS).
	OperationFloatAdd32Bits = "FADDS"

	// OperationFloatSubtract32Bits subtracts float32 values. FSUBS Fs, Fd computes Fd - Fs.
	OperationFloatSubtract32Bits = "FSUBS"

	// OperationFloatMultiply32Bits multiplies float32 values (FMULS).
	OperationFloatMultiply32Bits = "FMULS"

	// OperationFloatDivide32Bits divides float32 values. FDIVS Fs, Fd computes Fd / Fs.
	OperationFloatDivide32Bits = "FDIVS"

	// OperationFloatSquareRoot32Bits computes single-precision sqrt (FSQRTS).
	OperationFloatSquareRoot32Bits = "FSQRTS"

	// OperationFloatMultiplyAdd64Bits computes a fused float64 multiply-add. FMADD Fa, Fb,
	// Fd computes Fd = Fa*Fb + Fd.
	OperationFloatMultiplyAdd64Bits = "FMADD"

	// OperationFloatMultiplyAdd32Bits computes a fused float32 multiply-add. FMADDS Fa, Fb,
	// Fd computes Fd = Fa*Fb + Fd.
	OperationFloatMultiplyAdd32Bits = "FMADDS"

	// OperationFloatMultiplySubtract64Bits computes a fused float64 multiply-subtract. FMSUB
	// Fa, Fb, Fd computes Fd = Fa*Fb - Fd.
	OperationFloatMultiplySubtract64Bits = "FMSUB"

	// OperationFloatMultiplySubtract32Bits computes a fused float32 multiply-subtract.
	// FMSUBS Fa, Fb, Fd computes Fd = Fa*Fb - Fd.
	OperationFloatMultiplySubtract32Bits = "FMSUBS"

	// OperationFloatAbsolute64Bits computes |Fs| into Fd (FABS).
	OperationFloatAbsolute64Bits = "FABS"

	// OperationFloatNegate64Bits computes -Fs into Fd (FNEG).
	OperationFloatNegate64Bits = "FNEG"

	// OperationFloatCopySign64Bits copies the sign of Fsign onto |Fmag| in CPSDR Fsign,
	// Fmag, Fd.
	OperationFloatCopySign64Bits = "CPSDR"

	// OperationFloatConvertDoubleToSingle rounds float64 to float32 (LEDBR).
	OperationFloatConvertDoubleToSingle = "LEDBR"

	// OperationFloatConvertSingleToDouble widens float32 to float64 (LDEBR).
	OperationFloatConvertSingleToDouble = "LDEBR"

	// OperationFloatConvertFromInt64 converts signed int64 in GPR to float64 in FPR
	// (CDGBRA).
	OperationFloatConvertFromInt64 = "CDGBRA"

	// OperationFloatConvertFromUint64 converts unsigned uint64 in GPR to float64 in FPR
	// (CDLGBR).
	OperationFloatConvertFromUint64 = "CDLGBR"

	// OperationFloatConvertToInt64 converts float64 in FPR to signed int64 in GPR (CGDBRA).
	OperationFloatConvertToInt64 = "CGDBRA"

	// OperationVectorLoad loads 16 bytes from memory into a vector register (VL, z13 VX).
	// Displacement must be in [0, 4095].
	OperationVectorLoad = "VL"

	// OperationVectorStore stores 16 bytes from a vector register to memory (VST, z13 VX).
	// Displacement must be in [0, 4095].
	OperationVectorStore = "VST"

	// OperationVectorLoadMultiple loads consecutive vector registers from memory in VLM
	// d(Rb), Vfirst, Vlast.
	OperationVectorLoadMultiple = "VLM"

	// OperationVectorStoreMultiple stores consecutive vector registers to memory in VSTM
	// Vfirst, Vlast, d(Rb).
	OperationVectorStoreMultiple = "VSTM"

	// OperationVectorLoadWithLength loads the bytes up to the highest byte index in Rlen
	// into a vector register, zeroing the rest in VLL Rlen, d(Rb), Vd.
	OperationVectorLoadWithLength = "VLL"

	// OperationVectorStoreWithLength stores the bytes up to the highest byte index in Rlen
	// from a vector register in VSTL Rlen, Vs, d(Rb).
	OperationVectorStoreWithLength = "VSTL"

	// OperationVectorStoreRightmostWithLength stores the rightmost bytes of a vector
	// register up to an immediate highest byte index in VSTRL Vs, $index, d(Rb) (z14 VXE).
	OperationVectorStoreRightmostWithLength = "VSTRL"

	// OperationVectorLoadToBlockBoundary loads bytes into a vector register without crossing
	// the block boundary selected by $mask in VLBB $mask, d(Rb), Vd.
	OperationVectorLoadToBlockBoundary = "VLBB"

	// OperationVectorLoadLogicalElementAndZeroByte loads one byte into byte 7 of a vector
	// register and zeroes every other byte (VLLEZB).
	OperationVectorLoadLogicalElementAndZeroByte = "VLLEZB"

	// OperationVectorLoadLogicalElementAndZeroHalfword loads one halfword into halfword 3 of
	// a vector register and zeroes every other byte (VLLEZH).
	OperationVectorLoadLogicalElementAndZeroHalfword = "VLLEZH"

	// OperationVectorLoadLogicalElementAndZeroWord loads one word into word 1 of a vector
	// register and zeroes every other byte (VLLEZF).
	OperationVectorLoadLogicalElementAndZeroWord = "VLLEZF"

	// OperationVectorLoadLogicalElementAndZeroDoubleword loads one doubleword into
	// doubleword 0 of a vector register and zeroes doubleword 1 (VLLEZG).
	OperationVectorLoadLogicalElementAndZeroDoubleword = "VLLEZG"

	// OperationVectorLoadElementByte loads one byte from memory into byte $index of a vector
	// register, leaving the other bytes unchanged in VLEB $index, d(Rb), Vd.
	OperationVectorLoadElementByte = "VLEB"

	// OperationVectorLoadElementHalfword loads one halfword from memory into halfword $index
	// of a vector register, leaving the others unchanged in VLEH $index, d(Rb), Vd.
	OperationVectorLoadElementHalfword = "VLEH"

	// OperationVectorLoadElementWord loads one word from memory into word $index of a vector
	// register, leaving the others unchanged in VLEF $index, d(Rb), Vd.
	OperationVectorLoadElementWord = "VLEF"

	// OperationVectorLoadElementDoubleword loads one doubleword from memory into doubleword
	// $index of a vector register, leaving the other unchanged in VLEG $index, d(Rb), Vd.
	OperationVectorLoadElementDoubleword = "VLEG"

	// OperationVectorLoadElementImmediateByte sets byte $index of a vector register to a
	// signed immediate, leaving the other bytes unchanged in VLEIB $index, $imm, Vd.
	OperationVectorLoadElementImmediateByte = "VLEIB"

	// OperationVectorLoadElementImmediateHalfword sets halfword $index of a vector register
	// to a signed immediate, leaving the others unchanged in VLEIH $index, $imm, Vd.
	OperationVectorLoadElementImmediateHalfword = "VLEIH"

	// OperationVectorLoadElementImmediateWord sets word $index of a vector register to a
	// sign-extended immediate, leaving the others unchanged in VLEIF $index, $imm, Vd.
	OperationVectorLoadElementImmediateWord = "VLEIF"

	// OperationVectorLoadElementImmediateDoubleword sets doubleword $index of a vector
	// register to a sign-extended immediate, leaving the other unchanged in VLEIG $index,
	// $imm, Vd.
	OperationVectorLoadElementImmediateDoubleword = "VLEIG"

	// OperationVectorStoreElementByte stores byte $index of a vector register to memory in
	// VSTEB $index, Vs, d(Rb).
	OperationVectorStoreElementByte = "VSTEB"

	// OperationVectorStoreElementHalfword stores halfword $index of a vector register to
	// memory in VSTEH $index, Vs, d(Rb).
	OperationVectorStoreElementHalfword = "VSTEH"

	// OperationVectorStoreElementWord stores word $index of a vector register to memory in
	// VSTEF $index, Vs, d(Rb).
	OperationVectorStoreElementWord = "VSTEF"

	// OperationVectorStoreElementDoubleword stores doubleword $index of a vector register to
	// memory in VSTEG $index, Vs, d(Rb).
	OperationVectorStoreElementDoubleword = "VSTEG"

	// OperationVectorLoadAndReplicate loads one element of the size selected by $mask and
	// replicates it across a vector register in VLREP $mask, d(Rb), Vd.
	OperationVectorLoadAndReplicate = "VLREP"

	// OperationVectorLoadAndReplicateByte loads one byte and replicates it across 16 bytes
	// (VLREPB).
	OperationVectorLoadAndReplicateByte = "VLREPB"

	// OperationVectorLoadAndReplicateHalfword loads one halfword and replicates it across 8
	// halfwords (VLREPH).
	OperationVectorLoadAndReplicateHalfword = "VLREPH"

	// OperationVectorLoadAndReplicateWord loads one word and replicates it across 4 words
	// (VLREPF).
	OperationVectorLoadAndReplicateWord = "VLREPF"

	// OperationVectorLoadAndReplicateDoubleword loads one doubleword and replicates it
	// across 2 doublewords (VLREPG).
	OperationVectorLoadAndReplicateDoubleword = "VLREPG"

	// OperationVectorGatherElementWord loads word $index of a vector register from the
	// address formed by base, displacement and word $index of the index vector in VGEF
	// $index, d(Rb)(Vx*1), Vd.
	OperationVectorGatherElementWord = "VGEF"

	// OperationVectorGatherElementDoubleword loads doubleword $index of a vector register
	// from the address formed by base, displacement and doubleword $index of the index
	// vector in VGEG $index, d(Rb)(Vx*1), Vd.
	OperationVectorGatherElementDoubleword = "VGEG"

	// OperationVectorScatterElementWord stores word $index of a vector register to the
	// address formed by base, displacement and word $index of the index vector in VSCEF
	// $index, Vs, d(Rb)(Vx*1).
	OperationVectorScatterElementWord = "VSCEF"

	// OperationVectorScatterElementDoubleword stores doubleword $index of a vector register
	// to the address formed by base, displacement and doubleword $index of the index vector
	// in VSCEG $index, Vs, d(Rb)(Vx*1).
	OperationVectorScatterElementDoubleword = "VSCEG"

	// OperationVectorLoadRegister copies one vector register to another (VLR).
	OperationVectorLoadRegister = "VLR"

	// OperationVectorZero clears a vector register to all zero bits (VZERO).
	OperationVectorZero = "VZERO"

	// OperationVectorOne sets a vector register to all one bits (VONE).
	OperationVectorOne = "VONE"

	// OperationVectorLoadFromGeneralDoubleword inserts a 64-bit GPR into doubleword lane
	// $lane (0 or 1) of a vector register in VLVGG $lane, Rs, Vd.
	OperationVectorLoadFromGeneralDoubleword = "VLVGG"

	// OperationVectorLoadFromGeneralByte inserts the low byte of a GPR into byte $index of a
	// vector register in VLVGB $index, Rs, Vd.
	OperationVectorLoadFromGeneralByte = "VLVGB"

	// OperationVectorLoadFromGeneralHalfword inserts the low halfword of a GPR into halfword
	// $index of a vector register in VLVGH $index, Rs, Vd.
	OperationVectorLoadFromGeneralHalfword = "VLVGH"

	// OperationVectorLoadFromGeneralWord inserts the low word of a GPR into word $index of a
	// vector register in VLVGF $index, Rs, Vd.
	OperationVectorLoadFromGeneralWord = "VLVGF"

	// OperationVectorExtractToGeneralDoubleword extracts doubleword lane $lane (0 or 1) of a
	// vector register into a GPR with VLGVG $lane, Vs, Rd.
	OperationVectorExtractToGeneralDoubleword = "VLGVG"

	// OperationVectorLoadFromGeneralPair loads two GPRs into a vector register in VLVGP Rhi,
	// Rlo, Vd.
	OperationVectorLoadFromGeneralPair = "VLVGP"

	// OperationVectorReplicateByte replicates byte $index of Vs across 16 lanes (VREPB).
	OperationVectorReplicateByte = "VREPB"

	// OperationVectorReplicateHalfword replicates halfword $index of Vs across 8 lanes
	// (VREPH).
	OperationVectorReplicateHalfword = "VREPH"

	// OperationVectorReplicateWord replicates word $index of Vs across 4 lanes (VREPF).
	OperationVectorReplicateWord = "VREPF"

	// OperationVectorReplicateDoubleword replicates doubleword $index of Vs across 2 lanes
	// (VREPG).
	OperationVectorReplicateDoubleword = "VREPG"

	// OperationVectorReplicateImmediateByte splats the low 8 bits of a 16-bit signed
	// immediate across 16 bytes (VREPIB).
	OperationVectorReplicateImmediateByte = "VREPIB"

	// OperationVectorReplicateImmediateWord splats a 16-bit signed immediate across 4 words
	// (VREPIF).
	OperationVectorReplicateImmediateWord = "VREPIF"

	// OperationVectorReplicateImmediateDoubleword splats a 16-bit signed immediate across 2
	// doublewords (VREPIG).
	OperationVectorReplicateImmediateDoubleword = "VREPIG"

	// OperationVectorPermute permutes bytes from Va||Vb using indices from Vc.
	//
	// Write VPERM Va, Vb, Vc, Vd.
	OperationVectorPermute = "VPERM"

	// OperationVectorPermuteDoublewordImmediate combines doublewords of Va and Vb in VPDI
	// $m4, Va, Vb, Vd.
	OperationVectorPermuteDoublewordImmediate = "VPDI"

	// OperationVectorSelect selects bits per lane. VSEL Va, Vb, Vc, Vd computes (Va & Vc) |
	// (Vb & ~Vc).
	OperationVectorSelect = "VSEL"

	// OperationVectorShiftLeftDoubleByByte shifts Va||Vb left by $bytes in VSLDB $bytes, Va,
	// Vb, Vd.
	OperationVectorShiftLeftDoubleByByte = "VSLDB"

	// OperationVectorShiftLeftElementByte shifts each byte left by the count modulo 8 in
	// VESLB shift, Vs, Vd.
	OperationVectorShiftLeftElementByte = "VESLB"

	// OperationVectorShiftLeftElementHalfword shifts each halfword left by the count modulo
	// 16 in VESLH shift, Vs, Vd.
	OperationVectorShiftLeftElementHalfword = "VESLH"

	// OperationVectorShiftLeftElementWord shifts each word left by the count modulo 32 in
	// VESLF shift, Vs, Vd.
	OperationVectorShiftLeftElementWord = "VESLF"

	// OperationVectorShiftLeftElementDoubleword shifts each doubleword left by the count
	// modulo 64 in VESLG shift, Vs, Vd.
	OperationVectorShiftLeftElementDoubleword = "VESLG"

	// OperationVectorShiftRightLogicalElementByte shifts each byte right logically by the
	// count modulo 8 in VESRLB shift, Vs, Vd.
	OperationVectorShiftRightLogicalElementByte = "VESRLB"

	// OperationVectorShiftRightLogicalElementHalfword shifts each halfword right logically
	// by the count modulo 16 in VESRLH shift, Vs, Vd.
	OperationVectorShiftRightLogicalElementHalfword = "VESRLH"

	// OperationVectorShiftRightLogicalElementWord shifts each word right logically by the
	// count modulo 32 in VESRLF shift, Vs, Vd.
	OperationVectorShiftRightLogicalElementWord = "VESRLF"

	// OperationVectorShiftRightLogicalElementDoubleword shifts each doubleword right
	// logically by the count modulo 64 in VESRLG shift, Vs, Vd.
	OperationVectorShiftRightLogicalElementDoubleword = "VESRLG"

	// OperationVectorShiftRightArithmeticElementByte shifts each byte right arithmetically
	// by the count modulo 8 in VESRAB shift, Vs, Vd.
	OperationVectorShiftRightArithmeticElementByte = "VESRAB"

	// OperationVectorShiftRightArithmeticElementHalfword shifts each halfword right
	// arithmetically by the count modulo 16 in VESRAH shift, Vs, Vd.
	OperationVectorShiftRightArithmeticElementHalfword = "VESRAH"

	// OperationVectorShiftRightArithmeticElementWord shifts each word right arithmetically
	// by the count modulo 32 in VESRAF shift, Vs, Vd.
	OperationVectorShiftRightArithmeticElementWord = "VESRAF"

	// OperationVectorShiftRightArithmeticElementDoubleword shifts each doubleword right
	// arithmetically by the count modulo 64 in VESRAG shift, Vs, Vd.
	OperationVectorShiftRightArithmeticElementDoubleword = "VESRAG"

	// OperationVectorRotateLeftElementByte rotates each byte left by the count modulo 8 in
	// VERLLB shift, Vs, Vd.
	OperationVectorRotateLeftElementByte = "VERLLB"

	// OperationVectorRotateLeftElementHalfword rotates each halfword left by the count
	// modulo 16 in VERLLH shift, Vs, Vd.
	OperationVectorRotateLeftElementHalfword = "VERLLH"

	// OperationVectorRotateLeftElementWord rotates each word left by the count modulo 32 in
	// VERLLF shift, Vs, Vd.
	OperationVectorRotateLeftElementWord = "VERLLF"

	// OperationVectorRotateLeftElementDoubleword rotates each doubleword left by the count
	// modulo 64 in VERLLG shift, Vs, Vd.
	OperationVectorRotateLeftElementDoubleword = "VERLLG"

	// OperationVectorAnd computes bitwise AND of two vectors (VN).
	OperationVectorAnd = "VN"

	// OperationVectorAndNot computes bitwise AND-NOT. In Go Plan 9 syntax, VNC Va, Vb, Vd
	// computes Vd = Va &^ Vb (first source AND NOT second source).
	OperationVectorAndNot = "VNC"

	// OperationVectorOr computes bitwise OR of two vectors (VO).
	OperationVectorOr = "VO"

	// OperationVectorExclusiveOr computes bitwise XOR of two vectors (VX).
	OperationVectorExclusiveOr = "VX"

	// OperationVectorNor computes bitwise NOR of two vectors (VNO).
	OperationVectorNor = "VNO"

	// OperationVectorAddByte adds 16 byte lanes (VAB).
	OperationVectorAddByte = "VAB"

	// OperationVectorAddHalfword adds 8 halfword lanes (VAH).
	OperationVectorAddHalfword = "VAH"

	// OperationVectorAddWord adds 4 word lanes (VAF).
	OperationVectorAddWord = "VAF"

	// OperationVectorAddDoubleword adds 2 doubleword lanes (VAG).
	OperationVectorAddDoubleword = "VAG"

	// OperationVectorSubtractByte subtracts 16 byte lanes. In Go Plan 9 syntax, VSB Vsub,
	// Vlhs, Vd computes Vd = Vlhs - Vsub (second source minus first source).
	OperationVectorSubtractByte = "VSB"

	// OperationVectorSubtractHalfword subtracts 8 halfword lanes. VSH Vsub, Vlhs, Vd
	// computes Vd = Vlhs - Vsub.
	OperationVectorSubtractHalfword = "VSH"

	// OperationVectorSubtractWord subtracts 4 word lanes. VSF Vsub, Vlhs, Vd computes Vd =
	// Vlhs - Vsub.
	OperationVectorSubtractWord = "VSF"

	// OperationVectorSubtractDoubleword subtracts 2 doubleword lanes. VSG Vsub, Vlhs, Vd
	// computes Vd = Vlhs - Vsub.
	OperationVectorSubtractDoubleword = "VSG"

	// OperationVectorMultiplyLowWord multiplies 4 word lanes keeping the low 32 bits (VMLF).
	OperationVectorMultiplyLowWord = "VMLF"

	// OperationVectorCompareEqualByte compares 16 byte lanes for equality (VCEQB).
	OperationVectorCompareEqualByte = "VCEQB"

	// OperationVectorCompareEqualByteSetCC compares 16 byte lanes for equality and sets CC
	// (VCEQBS).
	OperationVectorCompareEqualByteSetCC = "VCEQBS"

	// OperationVectorCompareEqualWord compares 4 word lanes for equality (VCEQF).
	OperationVectorCompareEqualWord = "VCEQF"

	// OperationVectorCompareEqualDoubleword compares 2 doubleword lanes for equality
	// (VCEQG).
	OperationVectorCompareEqualDoubleword = "VCEQG"

	// OperationVectorCompareHighSignedByte tests Va > Vb signed per byte (VCHB).
	OperationVectorCompareHighSignedByte = "VCHB"

	// OperationVectorCompareHighUnsignedByte tests Va > Vb unsigned per byte (VCHLB).
	OperationVectorCompareHighUnsignedByte = "VCHLB"

	// OperationVectorElementCompareByte sets the condition code by comparing one signed byte
	// from Va and Vb with VECB Va, Vb.
	OperationVectorElementCompareByte = "VECB"

	// OperationVectorElementCompareHalfword sets the condition code by comparing one signed
	// halfword from Va and Vb with VECH Va, Vb.
	OperationVectorElementCompareHalfword = "VECH"

	// OperationVectorElementCompareWord sets the condition code by comparing one signed word
	// from Va and Vb with VECF Va, Vb.
	OperationVectorElementCompareWord = "VECF"

	// OperationVectorElementCompareDoubleword sets the condition code by comparing one
	// signed doubleword from Va and Vb with VECG Va, Vb.
	OperationVectorElementCompareDoubleword = "VECG"

	// OperationVectorElementCompareUnsignedByte sets the condition code by comparing one
	// unsigned byte from Va and Vb with VECLB Va, Vb.
	OperationVectorElementCompareUnsignedByte = "VECLB"

	// OperationVectorElementCompareUnsignedHalfword sets the condition code by comparing one
	// unsigned halfword from Va and Vb with VECLH Va, Vb.
	OperationVectorElementCompareUnsignedHalfword = "VECLH"

	// OperationVectorElementCompareUnsignedWord sets the condition code by comparing one
	// unsigned word from Va and Vb with VECLF Va, Vb.
	OperationVectorElementCompareUnsignedWord = "VECLF"

	// OperationVectorElementCompareUnsignedDoubleword sets the condition code by comparing
	// one unsigned doubleword from Va and Vb with VECLG Va, Vb.
	OperationVectorElementCompareUnsignedDoubleword = "VECLG"

	// OperationVectorFindElementEqualByte finds the first equal byte index (0..16) across 16
	// lanes (VFEEB).
	OperationVectorFindElementEqualByte = "VFEEB"

	// OperationVectorFindElementEqualByteZero finds the first equal or zero byte index
	// (VFEEZB).
	OperationVectorFindElementEqualByteZero = "VFEEZB"

	// OperationVectorFindAnyElementEqualByte finds the first byte of Vsrc matching any byte
	// in Vset with VFAEB Vsrc, Vset, Vd.
	OperationVectorFindAnyElementEqualByte = "VFAEB"

	// OperationVectorPopulationCount counts set bits per byte lane (VPOPCT).
	OperationVectorPopulationCount = "VPOPCT"

	// OperationVectorCountLeadingZerosByte counts leading zero bits per byte lane (VCLZB).
	OperationVectorCountLeadingZerosByte = "VCLZB"

	// OperationVectorCountLeadingZerosDoubleword counts leading zero bits per doubleword
	// lane (VCLZG).
	OperationVectorCountLeadingZerosDoubleword = "VCLZG"

	// OperationVectorCountTrailingZerosByte counts trailing zero bits per byte lane (VCTZB).
	OperationVectorCountTrailingZerosByte = "VCTZB"

	// OperationVectorCountTrailingZerosDoubleword counts trailing zero bits per doubleword
	// lane (VCTZG).
	OperationVectorCountTrailingZerosDoubleword = "VCTZG"

	// OperationVectorFloatAddDoubleword adds 2x float64 lanes (VFADB, z13 VX).
	OperationVectorFloatAddDoubleword = "VFADB"

	// OperationVectorFloatSubtractDoubleword subtracts 2x float64 lanes. In Go Plan 9
	// syntax, VFSDB Vsub, Vlhs, Vd computes Vd = Vlhs - Vsub (second source minus first
	// source).
	OperationVectorFloatSubtractDoubleword = "VFSDB"

	// OperationVectorFloatMultiplyDoubleword multiplies 2x float64 lanes (VFMDB, z13 VX).
	OperationVectorFloatMultiplyDoubleword = "VFMDB"

	// OperationVectorFloatDivideDoubleword divides 2x float64 lanes. In Go Plan 9 syntax,
	// VFDDB Vdiv, Vlhs, Vd computes Vd = Vlhs / Vdiv (second source divided by first
	// source).
	OperationVectorFloatDivideDoubleword = "VFDDB"

	// OperationVectorFloatMultiplyAddDoubleword computes 2x float64 fused multiply-add.
	// VFMADB Va, Vb, Vc, Vd computes Vd = Va*Vb + Vc (z13 VX).
	OperationVectorFloatMultiplyAddDoubleword = "VFMADB"

	// OperationVectorFloatMultiplySubtractDoubleword computes 2x float64 fused
	// multiply-subtract. VFMSDB Va, Vb, Vc, Vd computes Vd = Va*Vb - Vc (z13 VX).
	OperationVectorFloatMultiplySubtractDoubleword = "VFMSDB"

	// OperationVectorFloatSquareRootDoubleword computes 2x float64 sqrt (VFSQDB, z13 VX).
	OperationVectorFloatSquareRootDoubleword = "VFSQDB"

	// OperationVectorFloatMaximumDoubleword computes 2x float64 maximum in VFMAXDB $m6, Va,
	// Vb, Vd (z14 VXE).
	OperationVectorFloatMaximumDoubleword = "VFMAXDB"

	// OperationVectorFloatMinimumDoubleword computes 2x float64 minimum in VFMINDB $m6, Va,
	// Vb, Vd (z14 VXE).
	OperationVectorFloatMinimumDoubleword = "VFMINDB"

	// OperationVectorFloatMaximumWord computes 4x float32 maximum in VFMAXSB $m6, Va, Vb, Vd
	// (z14 VXE).
	OperationVectorFloatMaximumWord = "VFMAXSB"

	// OperationVectorFloatMinimumWord computes 4x float32 minimum in VFMINSB $m6, Va, Vb, Vd
	// (z14 VXE).
	OperationVectorFloatMinimumWord = "VFMINSB"

	// OperationVectorFloatMaximumScalarDoubleword computes the float64 maximum of doubleword
	// 0 only in WFMAXDB $m6, Va, Vb, Vd (z14 VXE).
	OperationVectorFloatMaximumScalarDoubleword = "WFMAXDB"

	// OperationVectorFloatMinimumScalarDoubleword computes the float64 minimum of doubleword
	// 0 only in WFMINDB $m6, Va, Vb, Vd (z14 VXE).
	OperationVectorFloatMinimumScalarDoubleword = "WFMINDB"

	// OperationVectorFloatMaximumScalarWord computes the float32 maximum of word 0 only in
	// WFMAXSB $m6, Va, Vb, Vd (z14 VXE).
	OperationVectorFloatMaximumScalarWord = "WFMAXSB"

	// OperationVectorFloatMinimumScalarWord computes the float32 minimum of word 0 only in
	// WFMINSB $m6, Va, Vb, Vd (z14 VXE).
	OperationVectorFloatMinimumScalarWord = "WFMINSB"

	// OperationVectorMultiplySumUnsignedDoubleword multiplies both unsigned doubleword pairs
	// and adds the two products and Vc into a 128-bit sum in VMSLG Va, Vb, Vc, Vd (z14 VXE).
	OperationVectorMultiplySumUnsignedDoubleword = "VMSLG"

	// OperationVectorMultiplySumUnsignedEvenDoubleword is VMSLG with the even product
	// doubled in VMSLEG Va, Vb, Vc, Vd (z14 VXE).
	OperationVectorMultiplySumUnsignedEvenDoubleword = "VMSLEG"

	// OperationVectorMultiplySumUnsignedOddDoubleword is VMSLG with the odd product doubled
	// in VMSLOG Va, Vb, Vc, Vd (z14 VXE).
	OperationVectorMultiplySumUnsignedOddDoubleword = "VMSLOG"

	// OperationVectorMultiplySumUnsignedEvenOddDoubleword is VMSLG with both products
	// doubled in VMSLEOG Va, Vb, Vc, Vd (z14 VXE).
	OperationVectorMultiplySumUnsignedEvenOddDoubleword = "VMSLEOG"

	// OperationCipherMessageWithAuthentication runs the cipher-with-authentication function
	// selected by R0 (KMA, z14 Message-Security-Assist 8).
	OperationCipherMessageWithAuthentication = "KMA"

	// OperationCipherMessageWithCounter runs the counter-mode cipher function selected by R0
	// (KMCTR, z196 Message-Security-Assist 4, available on every z13 or later machine).
	OperationCipherMessageWithCounter = "KMCTR"

	// OperationComputeDigitalSignatureAuthentication runs the digital signature function
	// selected by R0 (KDSA, z15 Message-Security-Assist 9).
	OperationComputeDigitalSignatureAuthentication = "KDSA"
)
