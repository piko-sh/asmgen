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

package asmgen_arch_s390x

import (
	"fmt"
	"strconv"
	"strings"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asms390x"
)

const (
	// maxBitPosition64 is the highest bit index (0..63) in a 64-bit register.
	maxBitPosition64 = 63

	// maxFindLeftmostOneEvenRegister is R8, the highest even general register usable as a
	// FLOGR destination because FLOGR clobbers Rd+1 and R10 is REGTMP.
	maxFindLeftmostOneEvenRegister = 8

	// vectorByteWidth is the size of an s390x vector register in bytes.
	vectorByteWidth = 16

	// halfwordBytes is the width of one 16-bit lane in bytes.
	halfwordBytes = 2

	// wordBytes is the width of one 32-bit lane in bytes.
	wordBytes = 4

	// doublewordBytes is the width of one 64-bit lane in bytes.
	doublewordBytes = 8

	// bitsPerWord64Immediate is $64 used to convert leading zeros of a trailing-1 mask to
	// trailing zeros.
	bitsPerWord64Immediate = "$64"

	// negativeOneImmediate is $-1 used for decrement and bitwise complement.
	negativeOneImmediate = "$-1"

	// shiftHalfwordImmediate shifts a 32-bit reversed word right by 16 bits for 16-bit byte
	// swaps and folds 16-bit halves during population count.
	shiftHalfwordImmediate = "$16"

	// popCountShift32 folds upper and lower 32-bit halves of byte population counts.
	popCountShift32 = "$32"

	// popCountShift8 folds adjacent bytes of byte population counts.
	popCountShift8 = "$8"

	// lowByteMask extracts the final 8-bit population count sum.
	lowByteMask = "$0xff"
)

// LoadLittleEndian64 emits MOVDBR to load a little-endian 64-bit integer into
// destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand, e.g. "(R2)".
// Takes destination (string) which receives the 64-bit value.
func (*S390XArch) LoadLittleEndian64(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadLittleEndian64", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64BitsByteReversed, memoryOperand+asmgen.OperandSeparator+destination)
}

// StoreLittleEndian64 emits MOVDBR to store a 64-bit integer in little-endian byte order.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 64-bit value.
// Takes memoryOperand (string) which is the Plan 9 memory destination.
func (*S390XArch) StoreLittleEndian64(e *asmgen.Emitter, source string, memoryOperand string) {
	if !e.RequireOperands("StoreLittleEndian64", source, memoryOperand) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64BitsByteReversed, source+asmgen.OperandSeparator+memoryOperand)
}

// LoadLittleEndian32ZeroExtend emits MOVWBR followed by MOVWZ so the upper 32 bits of
// destination are cleared (z/Architecture LRV leaves bits 0..31 unchanged).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the zero-extended 32-bit value.
func (*S390XArch) LoadLittleEndian32ZeroExtend(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadLittleEndian32ZeroExtend", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove32BitsByteReversed, memoryOperand+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveUnsigned32Bits, destination+asmgen.OperandSeparator+destination)
}

// LoadLittleEndian32SignExtend emits MOVWBR followed by MOVW so the loaded 32-bit
// little-endian value is sign-extended to 64 bits.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the sign-extended 32-bit value.
func (*S390XArch) LoadLittleEndian32SignExtend(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadLittleEndian32SignExtend", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove32BitsByteReversed, memoryOperand+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveSigned32Bits, destination+asmgen.OperandSeparator+destination)
}

// StoreLittleEndian32 emits MOVWBR to store the low 32 bits of source in little-endian
// byte order.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 32-bit value.
// Takes memoryOperand (string) which is the Plan 9 memory destination.
func (*S390XArch) StoreLittleEndian32(e *asmgen.Emitter, source string, memoryOperand string) {
	if !e.RequireOperands("StoreLittleEndian32", source, memoryOperand) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove32BitsByteReversed, source+asmgen.OperandSeparator+memoryOperand)
}

// LoadLittleEndian16ZeroExtend emits MOVHBR followed by MOVHZ so the upper 48 bits of
// destination are cleared (z/Architecture LRVH leaves bits 0..47 unchanged).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the zero-extended 16-bit value.
func (*S390XArch) LoadLittleEndian16ZeroExtend(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadLittleEndian16ZeroExtend", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove16BitsByteReversed, memoryOperand+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveUnsigned16Bits, destination+asmgen.OperandSeparator+destination)
}

// LoadLittleEndian16SignExtend emits MOVHBR followed by MOVH so the loaded 16-bit
// little-endian value is sign-extended to 64 bits.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the sign-extended 16-bit value.
func (*S390XArch) LoadLittleEndian16SignExtend(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadLittleEndian16SignExtend", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove16BitsByteReversed, memoryOperand+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveSigned16Bits, destination+asmgen.OperandSeparator+destination)
}

// StoreLittleEndian16 emits MOVHBR to store the low 16 bits of source in little-endian
// byte order.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 16-bit value.
// Takes memoryOperand (string) which is the Plan 9 memory destination.
func (*S390XArch) StoreLittleEndian16(e *asmgen.Emitter, source string, memoryOperand string) {
	if !e.RequireOperands("StoreLittleEndian16", source, memoryOperand) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove16BitsByteReversed, source+asmgen.OperandSeparator+memoryOperand)
}

// LoadBigEndian64 emits a native big-endian 64-bit load (MOVD).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the 64-bit value.
func (*S390XArch) LoadBigEndian64(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadBigEndian64", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, memoryOperand+asmgen.OperandSeparator+destination)
}

// StoreBigEndian64 emits a native big-endian 64-bit store (MOVD).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 64-bit value.
// Takes memoryOperand (string) which is the Plan 9 memory destination.
func (*S390XArch) StoreBigEndian64(e *asmgen.Emitter, source string, memoryOperand string) {
	if !e.RequireOperands("StoreBigEndian64", source, memoryOperand) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, source+asmgen.OperandSeparator+memoryOperand)
}

// LoadBigEndian32ZeroExtend emits a native big-endian zero-extending 32-bit load (MOVWZ).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the zero-extended 32-bit value.
func (*S390XArch) LoadBigEndian32ZeroExtend(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadBigEndian32ZeroExtend", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveUnsigned32Bits, memoryOperand+asmgen.OperandSeparator+destination)
}

// LoadBigEndian32SignExtend emits a native big-endian sign-extending 32-bit load (MOVW).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the sign-extended 32-bit value.
func (*S390XArch) LoadBigEndian32SignExtend(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadBigEndian32SignExtend", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveSigned32Bits, memoryOperand+asmgen.OperandSeparator+destination)
}

// StoreBigEndian32 emits a native big-endian 32-bit store (MOVW).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 32-bit value.
// Takes memoryOperand (string) which is the Plan 9 memory destination.
func (*S390XArch) StoreBigEndian32(e *asmgen.Emitter, source string, memoryOperand string) {
	if !e.RequireOperands("StoreBigEndian32", source, memoryOperand) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveSigned32Bits, source+asmgen.OperandSeparator+memoryOperand)
}

// LoadBigEndian16ZeroExtend emits a native big-endian zero-extending 16-bit load (MOVHZ).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the zero-extended 16-bit value.
func (*S390XArch) LoadBigEndian16ZeroExtend(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadBigEndian16ZeroExtend", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveUnsigned16Bits, memoryOperand+asmgen.OperandSeparator+destination)
}

// LoadBigEndian16SignExtend emits a native big-endian sign-extending 16-bit load (MOVH).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes memoryOperand (string) which is the Plan 9 memory operand.
// Takes destination (string) which receives the sign-extended 16-bit value.
func (*S390XArch) LoadBigEndian16SignExtend(e *asmgen.Emitter, memoryOperand string, destination string) {
	if !e.RequireOperands("LoadBigEndian16SignExtend", memoryOperand, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveSigned16Bits, memoryOperand+asmgen.OperandSeparator+destination)
}

// StoreBigEndian16 emits a native big-endian 16-bit store (MOVH).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 16-bit value.
// Takes memoryOperand (string) which is the Plan 9 memory destination.
func (*S390XArch) StoreBigEndian16(e *asmgen.Emitter, source string, memoryOperand string) {
	if !e.RequireOperands("StoreBigEndian16", source, memoryOperand) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveSigned16Bits, source+asmgen.OperandSeparator+memoryOperand)
}

// ByteSwap64 reverses all 8 bytes of source into destination using register-to-register
// MOVDBR (LRVGR).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the input general register.
// Takes destination (string) which receives the byte-reversed 64-bit value.
func (*S390XArch) ByteSwap64(e *asmgen.Emitter, source string, destination string) {
	if !e.RequireOperands("ByteSwap64", source, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64BitsByteReversed, source+asmgen.OperandSeparator+destination)
}

// ByteSwap32ZeroExtend reverses the low 4 bytes of source and zero-extends the result
// into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the input general register.
// Takes destination (string) which receives the zero-extended byte-reversed 32-bit value.
func (*S390XArch) ByteSwap32ZeroExtend(e *asmgen.Emitter, source string, destination string) {
	if !e.RequireOperands("ByteSwap32ZeroExtend", source, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove32BitsByteReversed, source+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveUnsigned32Bits, destination+asmgen.OperandSeparator+destination)
}

// ByteSwap16ZeroExtend reverses the low 2 bytes of source and zero-extends the result
// into destination without requiring a scratch register.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the input general register.
// Takes destination (string) which receives the zero-extended byte-reversed 16-bit value.
func (*S390XArch) ByteSwap16ZeroExtend(e *asmgen.Emitter, source string, destination string) {
	if !e.RequireOperands("ByteSwap16ZeroExtend", source, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove32BitsByteReversed, source+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asms390x.OperationMoveUnsigned32Bits, destination+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asms390x.OperationShiftRightLogical64Bits, shiftHalfwordImmediate+asmgen.OperandSeparator+destination)
}

// LoadVectorLittleEndian16 loads 8 little-endian 16-bit elements into destination in
// native big-endian lane order, using VLBRH on FeatureZ15VXE2+ or VL followed by VPERM
// with permuteVector (loaded from PermuteSwap16x8Bytes) on z13 and z14.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for none.
// Takes permuteVector (string) which holds PermuteSwap16x8Bytes (unused on
// FeatureZ15VXE2+).
// Takes destination (string) which receives the 8 big-endian 16-bit lanes.
func (a *S390XArch) LoadVectorLittleEndian16(
	e *asmgen.Emitter,
	displacement int,
	base string,
	index string,
	permuteVector string,
	destination string,
) {
	if a.featureLevel >= FeatureZ15VXE2 {
		a.EmitVLBRH(e, displacement, base, index, destination)
		return
	}
	emitVectorLoadAndPermute(e, displacement, base, index, permuteVector, destination)
}

// StoreVectorLittleEndian16 stores 8 native 16-bit lanes from source in little-endian
// element byte order, using VSTBRH on FeatureZ15VXE2+ or VPERM + VST on z13 and z14.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register.
// Takes permuteVector (string) which holds PermuteSwap16x8Bytes (unused on
// FeatureZ15VXE2+).
// Takes scratchVector (string) which holds the swapped vector on z13 and z14.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for none.
func (a *S390XArch) StoreVectorLittleEndian16(
	e *asmgen.Emitter,
	source string,
	permuteVector string,
	scratchVector string,
	displacement int,
	base string,
	index string,
) {
	if a.featureLevel >= FeatureZ15VXE2 {
		a.EmitVSTBRH(e, source, displacement, base, index)
		return
	}
	emitVectorPermuteAndStore(e, source, permuteVector, scratchVector, displacement, base, index)
}

// LoadVectorLittleEndian32 loads 4 little-endian 32-bit elements into destination in
// native big-endian lane order, using VLBRF on FeatureZ15VXE2+ or VL + VPERM with
// PermuteSwap32x4Bytes.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for none.
// Takes permuteVector (string) which holds PermuteSwap32x4Bytes (unused on
// FeatureZ15VXE2+).
// Takes destination (string) which receives the 4 big-endian 32-bit lanes.
func (a *S390XArch) LoadVectorLittleEndian32(
	e *asmgen.Emitter,
	displacement int,
	base string,
	index string,
	permuteVector string,
	destination string,
) {
	if a.featureLevel >= FeatureZ15VXE2 {
		a.EmitVLBRF(e, displacement, base, index, destination)
		return
	}
	emitVectorLoadAndPermute(e, displacement, base, index, permuteVector, destination)
}

// StoreVectorLittleEndian32 stores 4 native 32-bit lanes from source in little-endian
// element byte order, using VSTBRF on FeatureZ15VXE2+ or VPERM + VST on z13 and z14.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register.
// Takes permuteVector (string) which holds PermuteSwap32x4Bytes (unused on
// FeatureZ15VXE2+).
// Takes scratchVector (string) which holds the swapped vector on z13 and z14.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for none.
func (a *S390XArch) StoreVectorLittleEndian32(
	e *asmgen.Emitter,
	source string,
	permuteVector string,
	scratchVector string,
	displacement int,
	base string,
	index string,
) {
	if a.featureLevel >= FeatureZ15VXE2 {
		a.EmitVSTBRF(e, source, displacement, base, index)
		return
	}
	emitVectorPermuteAndStore(e, source, permuteVector, scratchVector, displacement, base, index)
}

// LoadVectorLittleEndian64 loads 2 little-endian 64-bit elements into destination in
// native big-endian lane order, using VLBRG on FeatureZ15VXE2+ or VL + VPERM with
// PermuteSwap64x2Bytes.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for none.
// Takes permuteVector (string) which holds PermuteSwap64x2Bytes (unused on
// FeatureZ15VXE2+).
// Takes destination (string) which receives the 2 big-endian 64-bit lanes.
func (a *S390XArch) LoadVectorLittleEndian64(
	e *asmgen.Emitter,
	displacement int,
	base string,
	index string,
	permuteVector string,
	destination string,
) {
	if a.featureLevel >= FeatureZ15VXE2 {
		a.EmitVLBRG(e, displacement, base, index, destination)
		return
	}
	emitVectorLoadAndPermute(e, displacement, base, index, permuteVector, destination)
}

// StoreVectorLittleEndian64 stores 2 native 64-bit lanes from source in little-endian
// element byte order, using VSTBRG on FeatureZ15VXE2+ or VPERM + VST on z13 and z14.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register.
// Takes permuteVector (string) which holds PermuteSwap64x2Bytes (unused on
// FeatureZ15VXE2+).
// Takes scratchVector (string) which holds the swapped vector on z13 and z14.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for none.
func (a *S390XArch) StoreVectorLittleEndian64(
	e *asmgen.Emitter,
	source string,
	permuteVector string,
	scratchVector string,
	displacement int,
	base string,
	index string,
) {
	if a.featureLevel >= FeatureZ15VXE2 {
		a.EmitVSTBRG(e, source, displacement, base, index)
		return
	}
	emitVectorPermuteAndStore(e, source, permuteVector, scratchVector, displacement, base, index)
}

// CountLeadingZeros64 counts leading zero bits (0..64) of source into evenDestination
// using FLOGR.
//
// evenDestination must be an even general register in R0, R2, R4, R6 or R8 because FLOGR
// also overwrites evenDestination+1 and R10 is reserved as REGTMP.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 64-bit input.
// Takes evenDestination (string) which is an even general register in R0..R8 receiving
// the leading zero count.
func (*S390XArch) CountLeadingZeros64(e *asmgen.Emitter, source string, evenDestination string) {
	if !e.RequireOperands("CountLeadingZeros64", source, evenDestination) {
		return
	}
	if !isValidFindLeftmostOneDestination(evenDestination) {
		e.Fail("CountLeadingZeros64 requires an even destination general register in R0..R8 (FLOGR clobbers Rd+1), got %q",
			evenDestination)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationFindLeftmostOne, source+asmgen.OperandSeparator+evenDestination)
}

// CountTrailingZeros64 writes the trailing zero count to evenDestination.
//
// Zero input gives 64. The operation overwrites scratch and the register following
// evenDestination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 64-bit input.
// Takes scratch (string) which is a temporary general register distinct from source,
// evenDestination and evenDestination+1.
// Takes evenDestination (string) which is an even general register in R0..R8 receiving
// the trailing zero count.
func (*S390XArch) CountTrailingZeros64(e *asmgen.Emitter, source string, scratch string, evenDestination string) {
	if !e.RequireOperands("CountTrailingZeros64", source, scratch, evenDestination) {
		return
	}
	sourceRegister := strings.TrimSpace(source)
	scratchRegister := strings.TrimSpace(scratch)
	destinationRegister := strings.TrimSpace(evenDestination)
	if !isValidFindLeftmostOneDestination(destinationRegister) {
		e.Fail("CountTrailingZeros64 requires an even destination general register in R0..R8 (FLOGR clobbers Rd+1), got %q",
			evenDestination)
		return
	}
	oddDestination := findLeftmostOneOddPartner(destinationRegister)
	if scratchRegister == sourceRegister || scratchRegister == destinationRegister || scratchRegister == oddDestination {
		e.Fail("CountTrailingZeros64 requires scratch %q to differ from source %q, %s and %s",
			scratch, source, destinationRegister, oddDestination)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationAdd64Bits,
		negativeOneImmediate+asmgen.OperandSeparator+sourceRegister+asmgen.OperandSeparator+scratchRegister)
	if sourceRegister != destinationRegister {
		e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, sourceRegister+asmgen.OperandSeparator+destinationRegister)
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationExclusiveOr64Bits, negativeOneImmediate+asmgen.OperandSeparator+destinationRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationAnd64Bits, destinationRegister+asmgen.OperandSeparator+scratchRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationFindLeftmostOne, scratchRegister+asmgen.OperandSeparator+destinationRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, bitsPerWord64Immediate+asmgen.OperandSeparator+scratchRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationSubtract64Bits,
		destinationRegister+asmgen.OperandSeparator+scratchRegister+asmgen.OperandSeparator+destinationRegister)
}

// PopulationCount64 counts all set bits (0..64) in source into destination using POPCNT
// followed by a byte-sum fold.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 64-bit input.
// Takes scratch (string) which is a temporary general register distinct from destination.
// Takes destination (string) which receives the total set-bit count in [0, 64].
func (*S390XArch) PopulationCount64(e *asmgen.Emitter, source string, scratch string, destination string) {
	if !e.RequireOperands("PopulationCount64", source, scratch, destination) {
		return
	}
	sourceRegister := strings.TrimSpace(source)
	scratchRegister := strings.TrimSpace(scratch)
	destinationRegister := strings.TrimSpace(destination)
	if scratchRegister == destinationRegister {
		e.Fail("PopulationCount64 requires scratch %q to differ from destination %q", scratch, destination)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationPopulationCountBytes, sourceRegister+asmgen.OperandSeparator+destinationRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationShiftRightLogical64Bits,
		popCountShift32+asmgen.OperandSeparator+destinationRegister+asmgen.OperandSeparator+scratchRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationAdd64Bits, scratchRegister+asmgen.OperandSeparator+destinationRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationShiftRightLogical64Bits,
		shiftHalfwordImmediate+asmgen.OperandSeparator+destinationRegister+asmgen.OperandSeparator+scratchRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationAdd64Bits, scratchRegister+asmgen.OperandSeparator+destinationRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationShiftRightLogical64Bits,
		popCountShift8+asmgen.OperandSeparator+destinationRegister+asmgen.OperandSeparator+scratchRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationAdd64Bits, scratchRegister+asmgen.OperandSeparator+destinationRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationAnd64Bits, lowByteMask+asmgen.OperandSeparator+destinationRegister)
}

// PermuteSwap16x8Bytes returns the 16-byte VPERM control table that byte-swaps each of
// the 8 16-bit lanes in a 128-bit vector. Emit with Emitter.DataBytes(symbol, flags,
// asmgen.BigEndian, PermuteSwap16x8Bytes()).
//
// Returns []byte which contains the 16 permutation indices.
func PermuteSwap16x8Bytes() []byte {
	return permuteSwapLaneBytes(halfwordBytes)
}

// PermuteSwap32x4Bytes returns the 16-byte VPERM control table that byte-swaps each of
// the 4 32-bit lanes in a 128-bit vector.
//
// Returns []byte which contains the 16 permutation indices.
func PermuteSwap32x4Bytes() []byte {
	return permuteSwapLaneBytes(wordBytes)
}

// PermuteSwap64x2Bytes returns the 16-byte VPERM control table that byte-swaps each of
// the 2 64-bit lanes in a 128-bit vector.
//
// Returns []byte which contains the 16 permutation indices.
func PermuteSwap64x2Bytes() []byte {
	return permuteSwapLaneBytes(doublewordBytes)
}

// PermuteReverse16Bytes returns the 16-byte VPERM control table that reverses all 16
// bytes of a 128-bit vector.
//
// Returns []byte which contains the 16 permutation indices.
func PermuteReverse16Bytes() []byte {
	return permuteSwapLaneBytes(vectorByteWidth)
}

// BitIndexFromLeastSignificantBit converts a standard least-significant-bit-first bit
// number (0..63) into IBM Z's most-significant-bit-first bit number (63..0) used by
// RISBGZ and bit-field instructions.
//
// Takes leastSignificantBit (int) which is the bit position in [0, 63] from the least
// significant end.
//
// Returns int which is 63 - leastSignificantBit.
// Returns error which wraps ErrInvalidOperand when leastSignificantBit is outside [0,
// 63].
func BitIndexFromLeastSignificantBit(leastSignificantBit int) (int, error) {
	if leastSignificantBit < 0 || leastSignificantBit > maxBitPosition64 {
		return 0, fmt.Errorf("%w: bit index %d out of range [0, %d]",
			ErrInvalidOperand, leastSignificantBit, maxBitPosition64)
	}
	return maxBitPosition64 - leastSignificantBit, nil
}

// permuteSwapLaneBytes constructs a 16-byte VPERM control table that reverses bytes
// within each laneWidth-byte lane.
//
// Takes laneWidth (int) which divides 16 (2, 4, 8 or 16).
//
// Returns []byte which contains the 16 permutation indices.
func permuteSwapLaneBytes(laneWidth int) []byte {
	table := make([]byte, vectorByteWidth)
	for index := range vectorByteWidth {
		laneStart := (index / laneWidth) * laneWidth
		offsetInLane := index % laneWidth
		table[index] = byte((laneStart + (laneWidth - 1 - offsetInLane)) & byteMask)
	}
	return table
}

// emitVectorLoadAndPermute emits VL followed by VPERM for z13 and z14 little-endian
// vector loads.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes displacement (int) which is the 12-bit unsigned displacement.
// Takes base (string) which is the base general register.
// Takes index (string) which is an optional index general register.
// Takes permuteVector (string) which holds the VPERM byte-swap table.
// Takes destination (string) which receives the byte-swapped vector.
func emitVectorLoadAndPermute(
	e *asmgen.Emitter,
	displacement int,
	base string,
	index string,
	permuteVector string,
	destination string,
) {
	baseRegister := strings.TrimSpace(base)
	indexRegister := strings.TrimSpace(index)
	permuteRegister := strings.TrimSpace(permuteVector)
	destinationRegister := strings.TrimSpace(destination)
	if displacement < 0 || displacement > maxVectorDisplacement {
		e.Fail("vector load displacement %d out of range [0, %d]", displacement, maxVectorDisplacement)
		return
	}
	if !e.RequireOperands("vector load on z13/z14", base, permuteVector, destination) {
		return
	}
	if baseRegister == registerZero || indexRegister == registerZero {
		e.Fail("vector load requires non-R0 base (%q) and non-R0 index (%q)", base, index)
		return
	}
	if destinationRegister == permuteRegister {
		e.Fail("vector load on z13/z14 requires distinct permuteVector (%q) and destination (%q)", permuteVector, destination)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationVectorLoad,
		formatVectorMemoryOperand(displacement, baseRegister, indexRegister)+asmgen.OperandSeparator+destinationRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationVectorPermute,
		destinationRegister+asmgen.OperandSeparator+destinationRegister+asmgen.OperandSeparator+permuteRegister+asmgen.OperandSeparator+destinationRegister)
}

// emitVectorPermuteAndStore emits VPERM into scratchVector followed by VST for z13 and
// z14 little-endian vector stores.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register.
// Takes permuteVector (string) which holds the VPERM byte-swap table.
// Takes scratchVector (string) which holds the byte-swapped copy so source is preserved.
// Takes displacement (int) which is the 12-bit unsigned displacement.
// Takes base (string) which is the base general register.
// Takes index (string) which is an optional index general register.
func emitVectorPermuteAndStore(
	e *asmgen.Emitter,
	source string,
	permuteVector string,
	scratchVector string,
	displacement int,
	base string,
	index string,
) {
	baseRegister := strings.TrimSpace(base)
	indexRegister := strings.TrimSpace(index)
	sourceRegister := strings.TrimSpace(source)
	permuteRegister := strings.TrimSpace(permuteVector)
	scratchRegister := strings.TrimSpace(scratchVector)
	if displacement < 0 || displacement > maxVectorDisplacement {
		e.Fail("vector store displacement %d out of range [0, %d]", displacement, maxVectorDisplacement)
		return
	}
	if !e.RequireOperands("vector store on z13/z14", source, permuteVector, scratchVector, base) {
		return
	}
	if baseRegister == registerZero || indexRegister == registerZero {
		e.Fail("vector store requires non-R0 base (%q) and non-R0 index (%q)", base, index)
		return
	}
	if scratchRegister == permuteRegister || scratchRegister == sourceRegister {
		e.Fail("vector store on z13/z14 requires scratchVector (%q) distinct from source (%q) and permuteVector (%q)",
			scratchVector, source, permuteVector)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationVectorPermute,
		sourceRegister+asmgen.OperandSeparator+sourceRegister+asmgen.OperandSeparator+permuteRegister+asmgen.OperandSeparator+scratchRegister)
	e.Columned(mnemonicColumnWidth, asms390x.OperationVectorStore,
		scratchRegister+asmgen.OperandSeparator+formatVectorMemoryOperand(displacement, baseRegister, indexRegister))
}

// formatVectorMemoryOperand formats displacement(base) or displacement(base)(index*1) for
// VL and VST.
//
// Takes displacement (int) which is the displacement in [0, 4095].
// Takes base (string) which is the base general register.
// Takes index (string) which is an optional index general register.
//
// Returns string which is the Plan 9 memory operand.
func formatVectorMemoryOperand(displacement int, base string, index string) string {
	prefix := ""
	if displacement != 0 || index != "" {
		prefix = strconv.Itoa(displacement)
	}
	if index == "" {
		return prefix + "(" + base + ")"
	}
	return prefix + "(" + base + ")(" + index + "*1)"
}

// isValidFindLeftmostOneDestination reports whether register is an even general register
// in R0..R8.
//
// Takes register (string) which is the candidate FLOGR destination register.
//
// Returns bool which is true for R0, R2, R4, R6 and R8.
func isValidFindLeftmostOneDestination(register string) bool {
	number, err := parseGeneralRegister(register)
	if err != nil {
		return false
	}
	return number <= maxFindLeftmostOneEvenRegister && number%2 == 0
}

// findLeftmostOneOddPartner returns the odd register R(n+1) clobbered alongside even
// register Rn.
//
// Takes evenRegister (string) which is a valid even general register R0..R8.
//
// Returns string which is the paired odd register name.
func findLeftmostOneOddPartner(evenRegister string) string {
	number, err := parseGeneralRegister(evenRegister)
	if err != nil {
		return ""
	}
	return "R" + strconv.Itoa(int(number)+1)
}
