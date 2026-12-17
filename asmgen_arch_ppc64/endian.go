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
	"fmt"
	"strconv"
	"strings"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmppc64"
)

const (
	// zeroIndexRegister is R0, used as the zero index in indexed memory operands
	// (Rbase)(R0).
	zeroIndexRegister = "R0"

	// vectorByteCount is the width of a 128-bit VMX or VSX vector register in bytes.
	vectorByteCount = 16

	// doublewordSwapPermuteImmediate is the XXPERMDI immediate that swaps the two 64-bit
	// halves of a VSX register.
	doublewordSwapPermuteImmediate = "$2"

	// byteIndexXorMask flips a byte index within a 16-byte vector for little-endian VPERM.
	byteIndexXorMask = 15

	// maxVectorPermuteIndex is the highest valid byte index across two concatenated 16-byte
	// vectors.
	maxVectorPermuteIndex = 31

	// power8CountLeadingZeroBias subtracts the 16 high zero bits from CNTLZW of a 16-bit
	// mask.
	power8CountLeadingZeroBias = "$-16"

	// decrementImmediate is $-1 used in branchless trailing-zero bit isolation.
	decrementImmediate = "$-1"

	// bitOffsetPerByte is the number of bits between adjacent byte lanes in a 128-bit
	// vector.
	bitOffsetPerByte = 8

	// leastSignificantBitOffsetInByte is the big-endian bit offset of the least significant
	// bit within a byte.
	leastSignificantBitOffsetInByte = 7

	// highByteOffsetIn128Bit is the big-endian bit offset of the lowest-addressed
	// little-endian byte's least significant bit in a 128-bit vector (byte 15, bit 7 = 127).
	highByteOffsetIn128Bit = 127
)

// endianAccess describes one endian-aware scalar load or store helper.
type endianAccess struct {
	// operation names the calling helper for error context, such as "LoadBigEndian64".
	operation string

	// nativeOperation is the load or store mnemonic used when the target byte order matches
	// desired.
	nativeOperation string

	// swappedOperation is the byte-reversed indexed mnemonic used otherwise.
	swappedOperation string

	// desired is the memory byte order the helper reads or writes.
	desired asmgen.ByteOrder
}

// LoadLittleEndian64 emits a 64-bit little-endian load from base into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
// Takes destination (string) which receives the loaded 64-bit value.
func (a *PPC64Arch) LoadLittleEndian64(e *asmgen.Emitter, base string, index string, destination string) {
	a.emitEndianLoad(e, endianAccess{
		operation:        "LoadLittleEndian64",
		nativeOperation:  asmppc64.OperationMove64Bits,
		swappedOperation: asmppc64.OperationMove64BitsByteReversed,
		desired:          asmgen.LittleEndian,
	}, base, index, destination)
}

// StoreLittleEndian64 emits a 64-bit little-endian store from source to base.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 64-bit value to store.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
func (a *PPC64Arch) StoreLittleEndian64(e *asmgen.Emitter, source string, base string, index string) {
	a.emitEndianStore(e, endianAccess{
		operation:        "StoreLittleEndian64",
		nativeOperation:  asmppc64.OperationMove64Bits,
		swappedOperation: asmppc64.OperationMove64BitsByteReversed,
		desired:          asmgen.LittleEndian,
	}, source, base, index)
}

// LoadLittleEndian32ZeroExtend emits a zero-extending 32-bit little-endian load from base
// into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
// Takes destination (string) which receives the zero-extended 32-bit value.
func (a *PPC64Arch) LoadLittleEndian32ZeroExtend(e *asmgen.Emitter, base string, index string, destination string) {
	a.emitEndianLoad(e, endianAccess{
		operation:        "LoadLittleEndian32ZeroExtend",
		nativeOperation:  asmppc64.OperationMoveUnsigned32Bits,
		swappedOperation: asmppc64.OperationMove32BitsByteReversed,
		desired:          asmgen.LittleEndian,
	}, base, index, destination)
}

// StoreLittleEndian32 emits a 32-bit little-endian store from source to base.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 32-bit value in its low half.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
func (a *PPC64Arch) StoreLittleEndian32(e *asmgen.Emitter, source string, base string, index string) {
	a.emitEndianStore(e, endianAccess{
		operation:        "StoreLittleEndian32",
		nativeOperation:  asmppc64.OperationMoveSigned32Bits,
		swappedOperation: asmppc64.OperationMove32BitsByteReversed,
		desired:          asmgen.LittleEndian,
	}, source, base, index)
}

// LoadLittleEndian16ZeroExtend emits a zero-extending 16-bit little-endian load from base
// into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
// Takes destination (string) which receives the zero-extended 16-bit value.
func (a *PPC64Arch) LoadLittleEndian16ZeroExtend(e *asmgen.Emitter, base string, index string, destination string) {
	a.emitEndianLoad(e, endianAccess{
		operation:        "LoadLittleEndian16ZeroExtend",
		nativeOperation:  asmppc64.OperationMoveUnsigned16Bits,
		swappedOperation: asmppc64.OperationMove16BitsByteReversed,
		desired:          asmgen.LittleEndian,
	}, base, index, destination)
}

// StoreLittleEndian16 emits a 16-bit little-endian store from source to base.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 16-bit value in its low 16 bits.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
func (a *PPC64Arch) StoreLittleEndian16(e *asmgen.Emitter, source string, base string, index string) {
	a.emitEndianStore(e, endianAccess{
		operation:        "StoreLittleEndian16",
		nativeOperation:  asmppc64.OperationMoveSigned16Bits,
		swappedOperation: asmppc64.OperationMove16BitsByteReversed,
		desired:          asmgen.LittleEndian,
	}, source, base, index)
}

// LoadBigEndian64 emits a 64-bit big-endian load from base into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
// Takes destination (string) which receives the loaded 64-bit value.
func (a *PPC64Arch) LoadBigEndian64(e *asmgen.Emitter, base string, index string, destination string) {
	a.emitEndianLoad(e, endianAccess{
		operation:        "LoadBigEndian64",
		nativeOperation:  asmppc64.OperationMove64Bits,
		swappedOperation: asmppc64.OperationMove64BitsByteReversed,
		desired:          asmgen.BigEndian,
	}, base, index, destination)
}

// StoreBigEndian64 emits a 64-bit big-endian store from source to base.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 64-bit value to store.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
func (a *PPC64Arch) StoreBigEndian64(e *asmgen.Emitter, source string, base string, index string) {
	a.emitEndianStore(e, endianAccess{
		operation:        "StoreBigEndian64",
		nativeOperation:  asmppc64.OperationMove64Bits,
		swappedOperation: asmppc64.OperationMove64BitsByteReversed,
		desired:          asmgen.BigEndian,
	}, source, base, index)
}

// LoadBigEndian32ZeroExtend emits a zero-extending 32-bit big-endian load from base into
// destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
// Takes destination (string) which receives the zero-extended 32-bit value.
func (a *PPC64Arch) LoadBigEndian32ZeroExtend(e *asmgen.Emitter, base string, index string, destination string) {
	a.emitEndianLoad(e, endianAccess{
		operation:        "LoadBigEndian32ZeroExtend",
		nativeOperation:  asmppc64.OperationMoveUnsigned32Bits,
		swappedOperation: asmppc64.OperationMove32BitsByteReversed,
		desired:          asmgen.BigEndian,
	}, base, index, destination)
}

// StoreBigEndian32 emits a 32-bit big-endian store from source to base.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 32-bit value in its low half.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
func (a *PPC64Arch) StoreBigEndian32(e *asmgen.Emitter, source string, base string, index string) {
	a.emitEndianStore(e, endianAccess{
		operation:        "StoreBigEndian32",
		nativeOperation:  asmppc64.OperationMoveSigned32Bits,
		swappedOperation: asmppc64.OperationMove32BitsByteReversed,
		desired:          asmgen.BigEndian,
	}, source, base, index)
}

// LoadBigEndian16ZeroExtend emits a zero-extending 16-bit big-endian load from base into
// destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
// Takes destination (string) which receives the zero-extended 16-bit value.
func (a *PPC64Arch) LoadBigEndian16ZeroExtend(e *asmgen.Emitter, base string, index string, destination string) {
	a.emitEndianLoad(e, endianAccess{
		operation:        "LoadBigEndian16ZeroExtend",
		nativeOperation:  asmppc64.OperationMoveUnsigned16Bits,
		swappedOperation: asmppc64.OperationMove16BitsByteReversed,
		desired:          asmgen.BigEndian,
	}, base, index, destination)
}

// StoreBigEndian16 emits a 16-bit big-endian store from source to base.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which holds the 16-bit value in its low 16 bits.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
func (a *PPC64Arch) StoreBigEndian16(e *asmgen.Emitter, source string, base string, index string) {
	a.emitEndianStore(e, endianAccess{
		operation:        "StoreBigEndian16",
		nativeOperation:  asmppc64.OperationMoveSigned16Bits,
		swappedOperation: asmppc64.OperationMove16BitsByteReversed,
		desired:          asmgen.BigEndian,
	}, source, base, index)
}

// ByteSwap64 reverses the eight bytes of source into destination.
//
// Before POWER10, source may equal destination. Both scratch registers must differ from
// destination and each other. The first scratch register must also differ from source.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the input register.
// Takes firstScratch (string) which is the first temporary general register (unused on
// POWER10).
// Takes secondScratch (string) which is the second temporary general register (unused on
// POWER10).
// Takes destination (string) which receives the byte-reversed 64-bit value.
func (a *PPC64Arch) ByteSwap64(
	e *asmgen.Emitter,
	source string,
	firstScratch string,
	secondScratch string,
	destination string,
) {
	if !e.RequireOperands("ppc64 ByteSwap64", source, destination) {
		return
	}
	if a.isaLevel >= ISAPower10 {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationByteReverse64Bits, source+asmgen.OperandSeparator+destination)
		return
	}
	if !e.RequireOperands("ppc64 ByteSwap64 below POWER10", firstScratch, secondScratch) {
		return
	}
	if firstScratch == secondScratch || firstScratch == destination || secondScratch == destination || firstScratch == source {
		e.Fail("ppc64 ByteSwap64 requires two distinct scratch registers different from destination, and a first scratch different from source, below POWER10")
		return
	}
	emitByteSwapWord(e, source, firstScratch)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftDoublewordImmediateClearLeft,
		"$32"+asmgen.OperandSeparator+source+asmgen.OperandSeparator+"$32"+asmgen.OperandSeparator+secondScratch)
	emitByteSwapWord(e, secondScratch, destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftDoublewordImmediateMaskInsert,
		"$32"+asmgen.OperandSeparator+firstScratch+asmgen.OperandSeparator+"$0"+asmgen.OperandSeparator+destination)
}

// ByteSwap32ZeroExtend reverses the low 4 bytes of source and zero-extends the result
// into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the input register.
// Takes scratch (string) which must differ from source for in-place swaps before POWER10.
// Takes destination (string) which receives the zero-extended byte-reversed 32-bit value.
func (a *PPC64Arch) ByteSwap32ZeroExtend(e *asmgen.Emitter, source string, scratch string, destination string) {
	if !e.RequireOperands("ppc64 ByteSwap32ZeroExtend", source, destination) {
		return
	}
	if a.isaLevel >= ISAPower10 {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationByteReverse32Bits, source+asmgen.OperandSeparator+destination)
		e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftDoublewordImmediateClearLeft, "$0, "+destination+", $32, "+destination)
		return
	}
	input := source
	if source == destination {
		if scratch == "" || scratch == destination {
			e.Fail("ppc64 ByteSwap32ZeroExtend requires a distinct scratch register when source equals destination")
			return
		}
		e.Columned(mnemonicColumnWidth, asmppc64.OperationMove64Bits, source+asmgen.OperandSeparator+scratch)
		input = scratch
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordAndMask, "$8, "+input+", $0x000000ff, "+destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordMaskInsert, "$24, "+input+", $0x0000ff00, "+destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordMaskInsert, "$8, "+input+", $0x00ff0000, "+destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordMaskInsert, "$24, "+input+", $0xff000000, "+destination)
}

// ByteSwap16ZeroExtend reverses the low 2 bytes of source and zero-extends the result
// into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the input register.
// Takes scratch (string) which must differ from source for in-place swaps before POWER10.
// Takes destination (string) which receives the zero-extended byte-reversed 16-bit value.
func (a *PPC64Arch) ByteSwap16ZeroExtend(e *asmgen.Emitter, source string, scratch string, destination string) {
	if !e.RequireOperands("ppc64 ByteSwap16ZeroExtend", source, destination) {
		return
	}
	if a.isaLevel >= ISAPower10 {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationByteReverse16Bits, source+asmgen.OperandSeparator+destination)
		e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftDoublewordImmediateClearLeft, "$0, "+destination+", $48, "+destination)
		return
	}
	input := source
	if source == destination {
		if scratch == "" || scratch == destination {
			e.Fail("ppc64 ByteSwap16ZeroExtend requires a distinct scratch register when source equals destination")
			return
		}
		e.Columned(mnemonicColumnWidth, asmppc64.OperationMove64Bits, source+asmgen.OperandSeparator+scratch)
		input = scratch
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordAndMask, "$24, "+input+", $0x000000ff, "+destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordMaskInsert, "$8, "+input+", $0x0000ff00, "+destination)
}

// LoadVector128 loads 16 bytes in native lane order.
//
// POWER8 little-endian loads need an extra doubleword swap to restore lane order.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
// Takes target (string) which is a V0-V31 or VS0-VS63 destination register.
func (a *PPC64Arch) LoadVector128(e *asmgen.Emitter, base string, index string, target string) {
	order, ok := a.requireByteOrder(e, "LoadVector128")
	if !ok || !requireNonZeroBase(e, "LoadVector128", base) || !e.RequireOperands("LoadVector128", target) {
		return
	}
	if a.isaLevel >= ISAPower9 {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorLoadIndexed, base+asmgen.OperandSeparator+indexOrZero(index)+asmgen.OperandSeparator+target)
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorLoadDoubleword2X, indexedOperand(base, index)+asmgen.OperandSeparator+target)
	if order.IsLittleEndian() {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorScalarPermuteDoublewordImmediate,
			target+asmgen.OperandSeparator+target+asmgen.OperandSeparator+doublewordSwapPermuteImmediate+asmgen.OperandSeparator+target)
	}
}

// StoreVector128 stores 16 bytes from source in native lane order to base. On POWER8
// little-endian, scratch holds the doubleword-swapped copy so source is preserved.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is a V0-V31 or VS0-VS63 source register.
// Takes scratch (string) which must not alias source on little-endian POWER8. Other
// targets ignore scratch.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
func (a *PPC64Arch) StoreVector128(e *asmgen.Emitter, source string, scratch string, base string, index string) {
	order, ok := a.requireByteOrder(e, "StoreVector128")
	if !ok || !requireNonZeroBase(e, "StoreVector128", base) || !e.RequireOperands("StoreVector128", source) {
		return
	}
	if a.isaLevel >= ISAPower9 {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorStoreIndexed, source+asmgen.OperandSeparator+base+asmgen.OperandSeparator+indexOrZero(index))
		return
	}
	if order.IsLittleEndian() {
		if scratch == "" || sameVectorScalarRegister(source, scratch) {
			e.Fail("StoreVector128 requires a scratch vector register distinct from source %q on POWER8 little-endian", source)
			return
		}
		e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorScalarPermuteDoublewordImmediate,
			source+asmgen.OperandSeparator+source+asmgen.OperandSeparator+doublewordSwapPermuteImmediate+asmgen.OperandSeparator+scratch)
		e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorStoreDoubleword2X, scratch+asmgen.OperandSeparator+indexedOperand(base, index))
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorStoreDoubleword2X, source+asmgen.OperandSeparator+indexedOperand(base, index))
}

// LoadVector128Unordered64 emits a bare LXVD2X load for lane-independent 64-bit element
// kernels (such as float64x2 arithmetic) without the POWER8 little-endian permute.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
// Takes target (string) which is a V0-V31 or VS0-VS63 destination register.
func (*PPC64Arch) LoadVector128Unordered64(e *asmgen.Emitter, base string, index string, target string) {
	if !requireNonZeroBase(e, "LoadVector128Unordered64", base) || !e.RequireOperands("LoadVector128Unordered64", target) {
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorLoadDoubleword2X, indexedOperand(base, index)+asmgen.OperandSeparator+target)
}

// StoreVector128Unordered64 emits a bare STXVD2X store pairing with
// LoadVector128Unordered64.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is a V0-V31 or VS0-VS63 source register.
// Takes base (string) which is the base address register (must not be R0).
// Takes index (string) which is an optional index register, or empty for zero index.
func (*PPC64Arch) StoreVector128Unordered64(e *asmgen.Emitter, source string, base string, index string) {
	if !requireNonZeroBase(e, "StoreVector128Unordered64", base) || !e.RequireOperands("StoreVector128Unordered64", source) {
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorStoreDoubleword2X, source+asmgen.OperandSeparator+indexedOperand(base, index))
}

// VectorPermuteControlBytes builds a VPERM control table in memory order.
//
// Indices 0 through 15 select bytes from the first vector and 16 through 31 from the
// second. Emit the table with Emitter.DataBytes and load it with LoadVector128.
//
// Takes logicalIndices ([vectorByteCount]byte) which selects a source byte for each
// output byte.
//
// Returns []byte which holds the 16 control bytes in memory order.
// Returns error when the adapter byte order is unknown or any index exceeds 31.
func (a *PPC64Arch) VectorPermuteControlBytes(logicalIndices [vectorByteCount]byte) ([]byte, error) {
	order := a.ByteOrder()
	if !order.Valid() {
		return nil, fmt.Errorf("%w: VectorPermuteControlBytes requires a concrete byte order", asmgen.ErrInvalidByteOrder)
	}
	control := make([]byte, vectorByteCount)
	for index, logical := range logicalIndices {
		if logical > maxVectorPermuteIndex {
			return nil, fmt.Errorf("%w: VPERM index %d at lane %d exceeds %d",
				asmgen.ErrInvalidOption, logical, index, maxVectorPermuteIndex)
		}
		if order.IsLittleEndian() {
			control[index] = logical ^ byteIndexXorMask
			continue
		}
		control[index] = logical
	}
	return control, nil
}

// ShiftConcatBytes extracts 16 consecutive memory bytes starting at shiftBytes from the
// concatenation of leftVector (memory bytes 0..15) and rightVector (memory bytes 16..31),
// hiding the VSLDOI direction flip between little-endian and big-endian ppc64.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes leftVector (string) which is a V0-V31 register holding bytes 0..15.
// Takes rightVector (string) which is a V0-V31 register holding bytes 16..31.
// Takes shiftBytes (int) which is the byte offset in [1, 15].
// Takes destination (string) which is a V0-V31 register receiving the shifted window.
func (a *PPC64Arch) ShiftConcatBytes(
	e *asmgen.Emitter,
	leftVector string,
	rightVector string,
	shiftBytes int,
	destination string,
) {
	order, ok := a.requireByteOrder(e, "ShiftConcatBytes")
	if !ok || !e.RequireOperands("ShiftConcatBytes", leftVector, rightVector, destination) {
		return
	}
	if shiftBytes <= 0 || shiftBytes >= vectorByteCount {
		e.Fail("ShiftConcatBytes shift %d out of range [1, 15]", shiftBytes)
		return
	}
	if order.IsLittleEndian() {
		shift := "$" + strconv.Itoa(vectorByteCount-shiftBytes)
		e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorShiftLeftDoubleOctetImmediate,
			shift+asmgen.OperandSeparator+rightVector+asmgen.OperandSeparator+leftVector+asmgen.OperandSeparator+destination)
		return
	}
	shift := "$" + strconv.Itoa(shiftBytes)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorShiftLeftDoubleOctetImmediate,
		shift+asmgen.OperandSeparator+leftVector+asmgen.OperandSeparator+rightVector+asmgen.OperandSeparator+destination)
}

// FirstMatchBit64 finds the bit index (0..63, or 64 if maskRegister is zero) of the first
// set bit from the lowest-addressed byte end of maskRegister (trailing zeros on
// little-endian, leading zeros on big-endian).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes maskRegister (string) which holds the 64-bit bitmask.
// Takes scratchRegister (string) which is a temporary general register used on POWER8
// little-endian.
// Takes destination (string) which receives the bit index in [0, 64].
func (a *PPC64Arch) FirstMatchBit64(e *asmgen.Emitter, maskRegister string, scratchRegister string, destination string) {
	order, ok := a.requireByteOrder(e, "FirstMatchBit64")
	if !ok || !e.RequireOperands("FirstMatchBit64", maskRegister, destination) {
		return
	}
	if order.IsBigEndian() {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationCountLeadingZeros64Bits, maskRegister+asmgen.OperandSeparator+destination)
		return
	}
	if a.isaLevel >= ISAPower9 {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationCountTrailingZeros64Bits, maskRegister+asmgen.OperandSeparator+destination)
		return
	}
	if scratchRegister == "" || scratchRegister == maskRegister {
		e.Fail("FirstMatchBit64 requires a distinct scratch register on POWER8 little-endian")
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationAdd, decrementImmediate+asmgen.OperandSeparator+maskRegister+asmgen.OperandSeparator+scratchRegister)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationAndNot, maskRegister+asmgen.OperandSeparator+scratchRegister+asmgen.OperandSeparator+scratchRegister)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationPopulationCount64Bits, scratchRegister+asmgen.OperandSeparator+destination)
}

// FirstMatchBytePermuteBytes returns the 16-byte VBPERMQ bit-index table used by
// FirstMatchByteVector16 on POWER8.
//
// The mask must start with the first byte in memory. Little-endian loads reverse the
// hardware byte positions, so the table compensates for that reversal.
//
// Emit the table with Emitter.DataBytes and load it with LoadVector128.
//
// Returns []byte which holds the 16 bit indices in memory order.
// Returns error when the adapter byte order is unknown.
func (a *PPC64Arch) FirstMatchBytePermuteBytes() ([]byte, error) {
	order := a.ByteOrder()
	if !order.Valid() {
		return nil, fmt.Errorf("%w: FirstMatchBytePermuteBytes requires a concrete byte order", asmgen.ErrInvalidByteOrder)
	}
	table := make([]byte, vectorByteCount)
	for index := range vectorByteCount {
		if order.IsLittleEndian() {
			table[vectorByteCount-1-index] = byte(highByteOffsetIn128Bit - index*bitOffsetPerByte)
			continue
		}
		table[index] = byte(index*bitOffsetPerByte + leastSignificantBitOffsetInByte)
	}
	return table, nil
}

// FirstMatchByteVector16 finds the lowest memory byte index (0..15, or 16 if none) whose
// least significant bit is 1 in maskVector (such as a VCMPEQUB result).
//
// On POWER9 and above it emits a single VCTZLSBB (little-endian) or VCLZLSBB
// (big-endian). On POWER8 it uses VBPERMQ with the table returned by
// FirstMatchBytePermuteBytes, MFVRD and CNTLZW.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes maskVector (string) which is a V0-V31 compare mask vector in native lane order.
// Takes permuteVector (string) which is a V0-V31 register holding
// FirstMatchBytePermuteBytes (unused on POWER9+).
// Takes scratchVector (string) which is a temporary V0-V31 register (unused on POWER9+).
// Takes destination (string) which is the general register receiving the index in [0,
// 16].
func (a *PPC64Arch) FirstMatchByteVector16(
	e *asmgen.Emitter,
	maskVector string,
	permuteVector string,
	scratchVector string,
	destination string,
) {
	order, ok := a.requireByteOrder(e, "FirstMatchByteVector16")
	if !ok || !e.RequireOperands("FirstMatchByteVector16", maskVector, destination) {
		return
	}
	if a.isaLevel >= ISAPower9 {
		if order.IsLittleEndian() {
			e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorCountTrailingZeroLeastSignificantBitsByte,
				maskVector+asmgen.OperandSeparator+destination)
			return
		}
		e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorCountLeadingZeroLeastSignificantBitsByte,
			maskVector+asmgen.OperandSeparator+destination)
		return
	}
	if permuteVector == "" || scratchVector == "" || sameVectorScalarRegister(permuteVector, scratchVector) {
		e.Fail("FirstMatchByteVector16 requires distinct non-empty permuteVector and scratchVector on POWER8")
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationVectorBitPermuteQuadword,
		maskVector+asmgen.OperandSeparator+permuteVector+asmgen.OperandSeparator+scratchVector)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationMoveFromVectorRegisterDoubleword, scratchVector+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationCountLeadingZeros32Bits, destination+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationAdd, power8CountLeadingZeroBias+asmgen.OperandSeparator+destination+asmgen.OperandSeparator+destination)
}

// emitEndianLoad emits either a native load or an indexed byte-reversed load depending on
// whether the requested order matches the target byte order.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes access (endianAccess) which names the helper, its byte order and mnemonics.
// Takes base (string) which is the base address register.
// Takes index (string) which is the optional index register.
// Takes destination (string) which is the target register.
func (a *PPC64Arch) emitEndianLoad(e *asmgen.Emitter, access endianAccess, base string, index string, destination string) {
	order, ok := a.requireByteOrder(e, access.operation)
	if !ok || !requireNonZeroBase(e, access.operation, base) || !e.RequireOperands(access.operation, destination) {
		return
	}
	if order == access.desired {
		e.Columned(mnemonicColumnWidth, access.nativeOperation, memoryOperand(base, index)+asmgen.OperandSeparator+destination)
		return
	}
	e.Columned(mnemonicColumnWidth, access.swappedOperation, indexedOperand(base, index)+asmgen.OperandSeparator+destination)
}

// emitEndianStore emits either a native store or an indexed byte-reversed store depending
// on whether the requested order matches the target byte order.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes access (endianAccess) which names the helper, its byte order and mnemonics.
// Takes source (string) which is the source register.
// Takes base (string) which is the base address register.
// Takes index (string) which is the optional index register.
func (a *PPC64Arch) emitEndianStore(e *asmgen.Emitter, access endianAccess, source string, base string, index string) {
	order, ok := a.requireByteOrder(e, access.operation)
	if !ok || !requireNonZeroBase(e, access.operation, base) || !e.RequireOperands(access.operation, source) {
		return
	}
	if order == access.desired {
		e.Columned(mnemonicColumnWidth, access.nativeOperation, source+asmgen.OperandSeparator+memoryOperand(base, index))
		return
	}
	e.Columned(mnemonicColumnWidth, access.swappedOperation, source+asmgen.OperandSeparator+indexedOperand(base, index))
}

// requireByteOrder returns the concrete target byte order or records an emission failure.
//
// Takes e (*asmgen.Emitter) which receives any recorded failure.
// Takes operation (string) which names the helper for error context.
//
// Returns asmgen.ByteOrder which is LittleEndian or BigEndian when ok is true.
// Returns bool which is false when the adapter targets ArchitecturePPC64X.
func (a *PPC64Arch) requireByteOrder(e *asmgen.Emitter, operation string) (asmgen.ByteOrder, bool) {
	order := a.ByteOrder()
	if !order.Valid() {
		e.Fail("%s requires a concrete byte order (use NewLittleEndian or NewBigEndian instead of NewShared): %w",
			operation, asmgen.ErrInvalidByteOrder)
		return asmgen.ByteOrderUnknown, false
	}
	return order, true
}

// emitByteSwapWord reverses the low four bytes of source and zero-extends the result.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which must differ from destination.
// Takes destination (string) which receives the zero-extended byte-reversed word.
func emitByteSwapWord(e *asmgen.Emitter, source string, destination string) {
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordAndMask,
		"$24"+asmgen.OperandSeparator+source+asmgen.OperandSeparator+"$0xffffffff"+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordMaskInsert,
		"$8"+asmgen.OperandSeparator+source+asmgen.OperandSeparator+"$0x00ff0000"+asmgen.OperandSeparator+destination)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationRotateLeftWordMaskInsert,
		"$8"+asmgen.OperandSeparator+source+asmgen.OperandSeparator+"$0x000000ff"+asmgen.OperandSeparator+destination)
}

// indexOrZero returns index when non-empty or R0 when empty.
//
// Takes index (string) which is an optional index register name.
//
// Returns string which is a valid register name.
func indexOrZero(index string) string {
	if index == "" {
		return zeroIndexRegister
	}
	return index
}

// memoryOperand formats a base-only "(base)" or indexed "(base)(index)" memory operand.
//
// Takes base (string) which is the base register name.
// Takes index (string) which is an optional index register name.
//
// Returns string which is the Plan 9 memory operand.
func memoryOperand(base string, index string) string {
	if index == "" || index == zeroIndexRegister {
		return "(" + base + ")"
	}
	return "(" + base + ")(" + index + ")"
}

// requireNonZeroBase records an emission failure when base is empty or R0.
//
// Takes e (*asmgen.Emitter) which receives any recorded failure.
// Takes operation (string) which names the helper for error context.
// Takes base (string) which is the candidate base register name.
//
// Returns bool which is false when base is unusable.
func requireNonZeroBase(e *asmgen.Emitter, operation string, base string) bool {
	trimmed := strings.TrimSpace(base)
	if trimmed == "" || trimmed == zeroIndexRegister {
		e.Fail("%s requires a non-empty non-R0 base register, got %q", operation, base)
		return false
	}
	return true
}

// indexedOperand always formats an indexed "(base)(index)" memory operand using R0 when
// index is empty, as required by MOV*BR and LXVD2X/STXVD2X.
//
// Takes base (string) which is the base register name.
// Takes index (string) which is an optional index register name.
//
// Returns string which is the Plan 9 indexed memory operand.
func indexedOperand(base string, index string) string {
	return "(" + base + ")(" + indexOrZero(index) + ")"
}
