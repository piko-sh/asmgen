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
	"encoding/binary"
	"fmt"
	"strings"

	"piko.sh/asmast/asmast_arch_s390x"
	"piko.sh/asmgen"
	"piko.sh/asmgen/asms390x"
	"piko.sh/asmgen/internal/bodyast"
)

const (
	// encodedInstructionLength is the width in bytes of every z/Architecture vector
	// instruction emitted by this file.
	encodedInstructionLength = 6

	// wordByteCount is the number of bytes emitted by the leading WORD directive.
	wordByteCount = 4

	// nibbleShift shifts a 4-bit field into the high nibble of a byte.
	nibbleShift = 4

	// nibbleMask masks a 4-bit register or mask field.
	nibbleMask = 0x0f

	// maxFourBitMask is the highest valid 4-bit z/Architecture instruction mask value.
	maxFourBitMask uint8 = 15

	// byteMask masks the low 8 bits before narrowing to byte.
	byteMask = 0xff

	// byteShift shifts an opcode byte out of a 16-bit opcode pair.
	byteShift = 8

	// maxVectorDisplacement is the maximum 12-bit unsigned displacement for VRX
	// instructions.
	maxVectorDisplacement = 4095

	// maxGeneralRegisterNumber is the highest s390x general register index (R15).
	maxGeneralRegisterNumber = 15

	// linkRegisterNumber is R14, the s390x link register holding the return address.
	linkRegisterNumber = 14

	// goroutinePointerNumber is R13, which Go reserves for the goroutine pointer g.
	goroutinePointerNumber = 13

	// float32ElementFormat is the z14 VXE element format code (2) for 4x float32.
	float32ElementFormat uint8 = 2

	// opcodeVectorFloatAdd is the 16-bit opcode for vector floating-point add (0xE7E3).
	opcodeVectorFloatAdd uint16 = 0xe7e3

	// opcodeVectorFloatSubtract is the 16-bit opcode for vector floating-point subtract
	// (0xE7E2).
	opcodeVectorFloatSubtract uint16 = 0xe7e2

	// opcodeVectorFloatMultiply is the 16-bit opcode for vector floating-point multiply
	// (0xE7E7).
	opcodeVectorFloatMultiply uint16 = 0xe7e7

	// opcodeVectorFloatDivide is the 16-bit opcode for vector floating-point divide
	// (0xE7E5).
	opcodeVectorFloatDivide uint16 = 0xe7e5

	// opcodeVectorFloatSquareRoot is the 16-bit opcode for vector floating-point square root
	// (0xE7CE).
	opcodeVectorFloatSquareRoot uint16 = 0xe7ce

	// opcodeVectorFloatMultiplyAdd is the 16-bit opcode for vector floating-point
	// multiply-and-add (0xE78F).
	opcodeVectorFloatMultiplyAdd uint16 = 0xe78f

	// opcodeVectorFloatMultiplySubtract is the 16-bit opcode for vector floating-point
	// multiply-and-subtract (0xE78E).
	opcodeVectorFloatMultiplySubtract uint16 = 0xe78e

	// opcodeVectorLoadByteReversed is the 16-bit VRX opcode for z15 VXE2 vector load
	// byte-reversed elements (0xE606).
	opcodeVectorLoadByteReversed uint16 = 0xe606

	// opcodeVectorStoreByteReversed is the 16-bit VRX opcode for z15 VXE2 vector store
	// byte-reversed elements (0xE60E).
	opcodeVectorStoreByteReversed uint16 = 0xe60e

	// elementSizeHalfword selects 16-bit halfword elements in VLBRH/VSTBRH.
	elementSizeHalfword uint8 = 1

	// elementSizeWord selects 32-bit word elements in VLBRF/VSTBRF.
	elementSizeWord uint8 = 2

	// elementSizeDoubleword selects 64-bit doubleword elements in VLBRG/VSTBRG.
	elementSizeDoubleword uint8 = 3

	// elementSizeQuadword selects 128-bit quadword byte reversal in VLBRQ/VSTBRQ.
	elementSizeQuadword uint8 = 4

	// rxbFirstBit sets bit 3 of the RXB field when the first vector register is V16-V31.
	rxbFirstBit uint8 = 0x8

	// rxbSecondBit sets bit 2 of the RXB field when the second vector register is V16-V31.
	rxbSecondBit uint8 = 0x4

	// rxbThirdBit sets bit 1 of the RXB field when the third vector register is V16-V31.
	rxbThirdBit uint8 = 0x2

	// rxbFourthBit sets bit 0 of the RXB field when the fourth vector register is V16-V31.
	rxbFourthBit uint8 = 0x1

	// generalRegisterBankSize is the number of s390x general registers (R0 through R15).
	generalRegisterBankSize = 16

	// floatingPointBankSize is the number of s390x floating-point registers (F0 through
	// F15).
	floatingPointBankSize = 16

	// vectorRegisterBankSize is the number of s390x vector registers (V0 through V31).
	vectorRegisterBankSize = 32
)

var (
	// s390xTables holds the Go assembler's s390x register tables from asmast.
	s390xTables = asmast_arch_s390x.New().Rules().Tables
)

// vrxInstruction describes one VRX byte-reversed vector load or store instruction.
type vrxInstruction struct {
	// name is the mnemonic for comments and error messages.
	name string

	// opcode is opcodeVectorLoadByteReversed or opcodeVectorStoreByteReversed.
	opcode uint16

	// elementSize selects the element width (1=H, 2=F, 3=G, 4=Q).
	elementSize uint8
}

// EmitVFASB emits a z14 VXE 4x float32 vector add computing destination = firstSource +
// secondSource as raw WORD and BYTE directives. The instruction requires FeatureZ14VXE or
// higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source vector register (V0-V31).
// Takes secondSource (string) which is the second source vector register (V0-V31).
// Takes destination (string) which is the destination vector register (V0-V31).
func (a *S390XArch) EmitVFASB(e *asmgen.Emitter, firstSource string, secondSource string, destination string) {
	a.emitFloat32VRRc(e, "VFASB", opcodeVectorFloatAdd, firstSource, secondSource, destination)
}

// EmitVFSSB emits a z14 VXE 4x float32 vector subtract computing destination = minuend -
// subtrahend. The instruction requires FeatureZ14VXE or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes subtrahend (string) which is the vector register subtracted.
// Takes minuend (string) which is the vector register subtracted from.
// Takes destination (string) which is the destination vector register.
func (a *S390XArch) EmitVFSSB(e *asmgen.Emitter, subtrahend string, minuend string, destination string) {
	a.emitFloat32VRRc(e, "VFSSB", opcodeVectorFloatSubtract, subtrahend, minuend, destination)
}

// EmitVFMSB emits a z14 VXE 4x float32 vector multiply computing destination =
// firstSource * secondSource. The instruction requires FeatureZ14VXE or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source vector register.
// Takes secondSource (string) which is the second source vector register.
// Takes destination (string) which is the destination vector register.
func (a *S390XArch) EmitVFMSB(e *asmgen.Emitter, firstSource string, secondSource string, destination string) {
	a.emitFloat32VRRc(e, "VFMSB", opcodeVectorFloatMultiply, firstSource, secondSource, destination)
}

// EmitVFDSB emits a z14 VXE 4x float32 vector divide computing destination = dividend /
// divisor. The instruction requires FeatureZ14VXE or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes divisor (string) which is the vector register divided by.
// Takes dividend (string) which is the vector register divided.
// Takes destination (string) which is the destination vector register.
func (a *S390XArch) EmitVFDSB(e *asmgen.Emitter, divisor string, dividend string, destination string) {
	a.emitFloat32VRRc(e, "VFDSB", opcodeVectorFloatDivide, divisor, dividend, destination)
}

// EmitVFSQSB emits a z14 VXE 4x float32 vector square root computing destination =
// sqrt(source). The instruction requires FeatureZ14VXE or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register.
// Takes destination (string) which is the destination vector register.
func (a *S390XArch) EmitVFSQSB(e *asmgen.Emitter, source string, destination string) {
	if a.featureLevel < FeatureZ14VXE {
		e.Fail("VFSQSB requires FeatureZ14VXE or higher (configured %s)", a.featureLevel)
		return
	}
	encoded, err := encodeVRRa(opcodeVectorFloatSquareRoot, destination, source, float32ElementFormat, 0, 0)
	if err != nil {
		e.Fail("VFSQSB: %w", err)
		return
	}
	emitRawSixBytes(e, encoded, "VFSQSB", source, destination)
}

// EmitVFMASB emits a z14 VXE 4x float32 fused multiply-add computing destination =
// firstSource*secondSource + addend. The instruction requires FeatureZ14VXE or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first multiplicand vector register.
// Takes secondSource (string) which is the second multiplicand vector register.
// Takes addend (string) which is the addend vector register.
// Takes destination (string) which is the destination vector register.
func (a *S390XArch) EmitVFMASB(
	e *asmgen.Emitter,
	firstSource string,
	secondSource string,
	addend string,
	destination string,
) {
	a.emitFloat32VRRe(e, "VFMASB", opcodeVectorFloatMultiplyAdd, destination, firstSource, secondSource, addend)
}

// EmitVFMSSB emits a z14 VXE 4x float32 fused multiply-subtract computing destination =
// firstSource*secondSource - subtrahend. The instruction requires FeatureZ14VXE or
// higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first multiplicand vector register.
// Takes secondSource (string) which is the second multiplicand vector register.
// Takes subtrahend (string) which is the subtrahend vector register.
// Takes destination (string) which is the destination vector register.
func (a *S390XArch) EmitVFMSSB(
	e *asmgen.Emitter,
	firstSource string,
	secondSource string,
	subtrahend string,
	destination string,
) {
	a.emitFloat32VRRe(e, "VFMSSB", opcodeVectorFloatMultiplySubtract, destination, firstSource, secondSource, subtrahend)
}

// EmitVLBRH emits a z15 VXE2 byte-reversed 8x16-bit vector load (vlbrh). The instruction
// requires FeatureZ15VXE2 or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for R0.
// Takes destination (string) which is the target vector register (V0-V31).
func (a *S390XArch) EmitVLBRH(e *asmgen.Emitter, displacement int, base string, index string, destination string) {
	a.emitByteReversedVRX(
		e,
		vrxInstruction{name: "VLBRH", opcode: opcodeVectorLoadByteReversed, elementSize: elementSizeHalfword},
		destination,
		displacement,
		base,
		index,
	)
}

// EmitVLBRF emits a z15 VXE2 byte-reversed 4x32-bit vector load (vlbrf). The instruction
// requires FeatureZ15VXE2 or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for R0.
// Takes destination (string) which is the target vector register (V0-V31).
func (a *S390XArch) EmitVLBRF(e *asmgen.Emitter, displacement int, base string, index string, destination string) {
	a.emitByteReversedVRX(
		e,
		vrxInstruction{name: "VLBRF", opcode: opcodeVectorLoadByteReversed, elementSize: elementSizeWord},
		destination,
		displacement,
		base,
		index,
	)
}

// EmitVLBRG emits a z15 VXE2 byte-reversed 2x64-bit vector load (vlbrg). The instruction
// requires FeatureZ15VXE2 or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for R0.
// Takes destination (string) which is the target vector register (V0-V31).
func (a *S390XArch) EmitVLBRG(e *asmgen.Emitter, displacement int, base string, index string, destination string) {
	a.emitByteReversedVRX(
		e,
		vrxInstruction{name: "VLBRG", opcode: opcodeVectorLoadByteReversed, elementSize: elementSizeDoubleword},
		destination,
		displacement,
		base,
		index,
	)
}

// EmitVLBRQ emits a z15 VXE2 full 16-byte reversed vector load (vlbrq). The instruction
// requires FeatureZ15VXE2 or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for R0.
// Takes destination (string) which is the target vector register (V0-V31).
func (a *S390XArch) EmitVLBRQ(e *asmgen.Emitter, displacement int, base string, index string, destination string) {
	a.emitByteReversedVRX(
		e,
		vrxInstruction{name: "VLBRQ", opcode: opcodeVectorLoadByteReversed, elementSize: elementSizeQuadword},
		destination,
		displacement,
		base,
		index,
	)
}

// EmitVSTBRH emits a z15 VXE2 byte-reversed 8x16-bit vector store (vstbrh). The
// instruction requires FeatureZ15VXE2 or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register (V0-V31).
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for R0.
func (a *S390XArch) EmitVSTBRH(e *asmgen.Emitter, source string, displacement int, base string, index string) {
	a.emitByteReversedVRX(
		e,
		vrxInstruction{name: "VSTBRH", opcode: opcodeVectorStoreByteReversed, elementSize: elementSizeHalfword},
		source,
		displacement,
		base,
		index,
	)
}

// EmitVSTBRF emits a z15 VXE2 byte-reversed 4x32-bit vector store (vstbrf). The
// instruction requires FeatureZ15VXE2 or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register (V0-V31).
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for R0.
func (a *S390XArch) EmitVSTBRF(e *asmgen.Emitter, source string, displacement int, base string, index string) {
	a.emitByteReversedVRX(
		e,
		vrxInstruction{name: "VSTBRF", opcode: opcodeVectorStoreByteReversed, elementSize: elementSizeWord},
		source,
		displacement,
		base,
		index,
	)
}

// EmitVSTBRG emits a z15 VXE2 byte-reversed 2x64-bit vector store (vstbrg). The
// instruction requires FeatureZ15VXE2 or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register (V0-V31).
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for R0.
func (a *S390XArch) EmitVSTBRG(e *asmgen.Emitter, source string, displacement int, base string, index string) {
	a.emitByteReversedVRX(
		e,
		vrxInstruction{name: "VSTBRG", opcode: opcodeVectorStoreByteReversed, elementSize: elementSizeDoubleword},
		source,
		displacement,
		base,
		index,
	)
}

// EmitVSTBRQ emits a z15 VXE2 full 16-byte reversed vector store (vstbrq). The
// instruction requires FeatureZ15VXE2 or higher.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source vector register (V0-V31).
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is an optional index general register, or empty for R0.
func (a *S390XArch) EmitVSTBRQ(e *asmgen.Emitter, source string, displacement int, base string, index string) {
	a.emitByteReversedVRX(
		e,
		vrxInstruction{name: "VSTBRQ", opcode: opcodeVectorStoreByteReversed, elementSize: elementSizeQuadword},
		source,
		displacement,
		base,
		index,
	)
}

// emitFloat32VRRc validates FeatureZ14VXE and emits a 3-register float32x4 instruction
// taking its operands in Go's VFADB order, so destination = op(secondOperand,
// firstOperand).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes name (string) which names the instruction for comments and errors.
// Takes opcode (uint16) which is the 16-bit z/Architecture opcode.
// Takes firstOperand (string) which is the VRR-c third operand (V3), written first in Go
// syntax.
// Takes secondOperand (string) which is the VRR-c second operand (V2), written second in
// Go syntax.
// Takes destination (string) which is the destination vector register (V1).
func (a *S390XArch) emitFloat32VRRc(
	e *asmgen.Emitter,
	name string,
	opcode uint16,
	firstOperand string,
	secondOperand string,
	destination string,
) {
	if a.featureLevel < FeatureZ14VXE {
		e.Fail("%s requires FeatureZ14VXE or higher (configured %s)", name, a.featureLevel)
		return
	}
	encoded, err := encodeVRRc(opcode, destination, secondOperand, firstOperand, float32ElementFormat, 0, 0)
	if err != nil {
		e.Fail("%s: %w", name, err)
		return
	}
	emitRawSixBytes(e, encoded, name, firstOperand, secondOperand, destination)
}

// emitFloat32VRRe validates FeatureZ14VXE and emits a 4-register float32x4 FMA or FMS
// instruction.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes name (string) which names the instruction for comments and errors.
// Takes opcode (uint16) which is the 16-bit z/Architecture opcode.
// Takes destination (string) which is the destination vector register.
// Takes firstSource (string) which is the first multiplicand vector register.
// Takes secondSource (string) which is the second multiplicand vector register.
// Takes thirdSource (string) which is the addend or subtrahend vector register.
func (a *S390XArch) emitFloat32VRRe(
	e *asmgen.Emitter,
	name string,
	opcode uint16,
	destination string,
	firstSource string,
	secondSource string,
	thirdSource string,
) {
	if a.featureLevel < FeatureZ14VXE {
		e.Fail("%s requires FeatureZ14VXE or higher (configured %s)", name, a.featureLevel)
		return
	}
	encoded, err := encodeVRRe(opcode, destination, firstSource, secondSource, thirdSource, 0, float32ElementFormat)
	if err != nil {
		e.Fail("%s: %w", name, err)
		return
	}
	emitRawSixBytes(e, encoded, name, firstSource, secondSource, thirdSource, destination)
}

// emitByteReversedVRX validates FeatureZ15VXE2 and emits a VLBR* or VSTBR* VRX
// instruction.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes instruction (vrxInstruction) which identifies the opcode and element width.
// Takes vectorRegister (string) which is the source or destination vector register.
// Takes displacement (int) which is the 12-bit unsigned displacement.
// Takes base (string) which is the base general register (must not be R0).
// Takes index (string) which is the optional index general register.
func (a *S390XArch) emitByteReversedVRX(
	e *asmgen.Emitter,
	instruction vrxInstruction,
	vectorRegister string,
	displacement int,
	base string,
	index string,
) {
	if a.featureLevel < FeatureZ15VXE2 {
		e.Fail("%s requires FeatureZ15VXE2 or higher (configured %s)", instruction.name, a.featureLevel)
		return
	}
	baseRegister := strings.TrimSpace(base)
	indexRegister := strings.TrimSpace(index)
	if reason, forbidden := forbiddenRegisters[baseRegister]; forbidden {
		e.Fail("%s base register %s is reserved (%s)", instruction.name, baseRegister, reason)
		return
	}
	if reason, forbidden := forbiddenRegisters[indexRegister]; forbidden {
		e.Fail("%s index register %s is reserved (%s)", instruction.name, indexRegister, reason)
		return
	}
	encoded, err := encodeVRX(instruction.opcode, vectorRegister, indexRegister, baseRegister, displacement, instruction.elementSize)
	if err != nil {
		e.Fail("%s: %w", instruction.name, err)
		return
	}
	memoryOperand := formatVectorMemoryOperand(displacement, baseRegister, indexRegister)
	if instruction.opcode == opcodeVectorStoreByteReversed {
		emitRawSixBytes(e, encoded, instruction.name, vectorRegister, memoryOperand)
		return
	}
	emitRawSixBytes(e, encoded, instruction.name, memoryOperand, vectorRegister)
}

// encodeVRRc encodes a 6-byte z/Architecture VRR-c vector instruction.
//
// Takes opcode (uint16) which is the 16-bit opcode (high byte at byte 0, low at byte 5).
// Takes destination (string) which is the destination vector register (V0-V31).
// Takes firstSource (string) which is the first source vector register (V0-V31).
// Takes secondSource (string) which is the second source vector register (V0-V31).
// Takes elementMask (uint8) which is the m4 element size or format mask.
// Takes singleElementMask (uint8) which is the m5 single-element control mask.
// Takes controlMask (uint8) which is the m6 rounding or comparison control mask.
//
// Returns [encodedInstructionLength]byte which holds the encoded big-endian instruction
// bytes.
// Returns error which wraps ErrInvalidOperand when any register name or mask is invalid.
func encodeVRRc(
	opcode uint16,
	destination string,
	firstSource string,
	secondSource string,
	elementMask uint8,
	singleElementMask uint8,
	controlMask uint8,
) ([encodedInstructionLength]byte, error) {
	if elementMask > maxFourBitMask || singleElementMask > maxFourBitMask || controlMask > maxFourBitMask {
		return [encodedInstructionLength]byte{}, fmt.Errorf("%w: VRR-c masks (%d, %d, %d) must be in [0, %d]", ErrInvalidOperand,
			elementMask, singleElementMask, controlMask, maxFourBitMask)
	}
	destinationIndex, err := parseVectorRegister(destination)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	firstIndex, err := parseVectorRegister(firstSource)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	secondIndex, err := parseVectorRegister(secondSource)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	return [encodedInstructionLength]byte{
		byte(opcode >> byteShift),
		(destinationIndex&nibbleMask)<<nibbleShift | (firstIndex & nibbleMask),
		(secondIndex & nibbleMask) << nibbleShift,
		(controlMask&nibbleMask)<<nibbleShift | (singleElementMask & nibbleMask),
		(elementMask&nibbleMask)<<nibbleShift | rxbMask(destinationIndex, firstIndex, secondIndex, 0),
		byte(opcode & byteMask),
	}, nil
}

// encodeVRRa encodes a 6-byte z/Architecture VRR-a vector instruction.
//
// Takes opcode (uint16) which is the 16-bit opcode.
// Takes destination (string) which is the destination vector register (V0-V31).
// Takes source (string) which is the source vector register (V0-V31).
// Takes elementMask (uint8) which is the m3 element format mask.
// Takes singleElementMask (uint8) which is the m4 single-element control mask.
// Takes controlMask (uint8) which is the m5 rounding or exception mask.
//
// Returns [encodedInstructionLength]byte which holds the encoded big-endian instruction
// bytes.
// Returns error which wraps ErrInvalidOperand when any register name or mask is invalid.
func encodeVRRa(
	opcode uint16,
	destination string,
	source string,
	elementMask uint8,
	singleElementMask uint8,
	controlMask uint8,
) ([encodedInstructionLength]byte, error) {
	if elementMask > maxFourBitMask || singleElementMask > maxFourBitMask || controlMask > maxFourBitMask {
		return [encodedInstructionLength]byte{}, fmt.Errorf("%w: VRR-a masks (%d, %d, %d) must be in [0, %d]", ErrInvalidOperand,
			elementMask, singleElementMask, controlMask, maxFourBitMask)
	}
	destinationIndex, err := parseVectorRegister(destination)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	sourceIndex, err := parseVectorRegister(source)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	return [encodedInstructionLength]byte{
		byte(opcode >> byteShift),
		(destinationIndex&nibbleMask)<<nibbleShift | (sourceIndex & nibbleMask),
		0,
		(controlMask&nibbleMask)<<nibbleShift | (singleElementMask & nibbleMask),
		(elementMask&nibbleMask)<<nibbleShift | rxbMask(destinationIndex, sourceIndex, 0, 0),
		byte(opcode & byteMask),
	}, nil
}

// encodeVRRe encodes a 6-byte z/Architecture VRR-e vector instruction (such as VFMASB).
//
// Takes opcode (uint16) which is the 16-bit opcode.
// Takes destination (string) which is the destination vector register (V0-V31).
// Takes firstSource (string) which is the first multiplicand vector register.
// Takes secondSource (string) which is the second multiplicand vector register.
// Takes thirdSource (string) which is the addend or subtrahend vector register.
// Takes singleElementMask (uint8) which is the m5 single-element control mask.
// Takes elementMask (uint8) which is the m6 element format mask.
//
// Returns [encodedInstructionLength]byte which holds the encoded big-endian instruction
// bytes.
// Returns error which wraps ErrInvalidOperand when any register name or mask is invalid.
func encodeVRRe(
	opcode uint16,
	destination string,
	firstSource string,
	secondSource string,
	thirdSource string,
	singleElementMask uint8,
	elementMask uint8,
) ([encodedInstructionLength]byte, error) {
	if singleElementMask > maxFourBitMask || elementMask > maxFourBitMask {
		return [encodedInstructionLength]byte{}, fmt.Errorf("%w: VRR-e masks (%d, %d) must be in [0, %d]", ErrInvalidOperand,
			singleElementMask, elementMask, maxFourBitMask)
	}
	destinationIndex, err := parseVectorRegister(destination)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	firstIndex, err := parseVectorRegister(firstSource)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	secondIndex, err := parseVectorRegister(secondSource)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	thirdIndex, err := parseVectorRegister(thirdSource)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	return [encodedInstructionLength]byte{
		byte(opcode >> byteShift),
		(destinationIndex&nibbleMask)<<nibbleShift | (firstIndex & nibbleMask),
		(secondIndex&nibbleMask)<<nibbleShift | (elementMask & nibbleMask),
		singleElementMask & nibbleMask,
		(thirdIndex&nibbleMask)<<nibbleShift | rxbMask(destinationIndex, firstIndex, secondIndex, thirdIndex),
		byte(opcode & byteMask),
	}, nil
}

// encodeVRX encodes a 6-byte z/Architecture VRX vector load or store instruction.
//
// Takes opcode (uint16) which is the 16-bit opcode (e.g. 0xE606 for VLBR, 0xE60E for
// VSTBR).
// Takes vectorRegister (string) which is the vector register (V0-V31).
// Takes index (string) which is the optional index general register (must not be R0), or
// empty.
// Takes base (string) which is the base general register (R1 through R15).
// Takes displacement (int) which is the 12-bit unsigned displacement in [0, 4095].
// Takes elementMask (uint8) which is the m3 element size or alignment mask in [0, 15].
//
// Returns [encodedInstructionLength]byte which holds the encoded big-endian instruction
// bytes.
// Returns error which wraps ErrInvalidOperand when any register, mask or displacement is
// invalid.
func encodeVRX(
	opcode uint16,
	vectorRegister string,
	index string,
	base string,
	displacement int,
	elementMask uint8,
) ([encodedInstructionLength]byte, error) {
	if displacement < 0 || displacement > maxVectorDisplacement {
		return [encodedInstructionLength]byte{},
			fmt.Errorf("%w: vector displacement %d out of range [0, %d]", ErrInvalidOperand, displacement, maxVectorDisplacement)
	}
	if elementMask > maxFourBitMask {
		return [encodedInstructionLength]byte{},
			fmt.Errorf("%w: VRX mask %d out of range [0, %d]", ErrInvalidOperand, elementMask, maxFourBitMask)
	}
	vectorIndex, err := parseVectorRegister(vectorRegister)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	indexNumber := uint8(0)
	if trimmedIndex := strings.TrimSpace(index); trimmedIndex != "" {
		indexNumber, err = parseGeneralRegister(trimmedIndex)
		if err != nil {
			return [encodedInstructionLength]byte{}, err
		}
		if indexNumber == 0 {
			return [encodedInstructionLength]byte{}, fmt.Errorf("%w: VRX cannot use R0 as index register", ErrInvalidOperand)
		}
	}
	baseNumber, err := parseGeneralRegister(base)
	if err != nil {
		return [encodedInstructionLength]byte{}, err
	}
	if baseNumber == 0 {
		return [encodedInstructionLength]byte{}, fmt.Errorf("%w: VRX cannot use R0 as base register", ErrInvalidOperand)
	}
	return [encodedInstructionLength]byte{
		byte(opcode >> byteShift),
		(vectorIndex&nibbleMask)<<nibbleShift | (indexNumber & nibbleMask),
		(baseNumber&nibbleMask)<<nibbleShift | byte((displacement>>byteShift)&nibbleMask),
		byte(displacement & byteMask),
		(elementMask&nibbleMask)<<nibbleShift | rxbMask(vectorIndex, 0, 0, 0),
		byte(opcode & byteMask),
	}, nil
}

// emitRawSixBytes writes a 6-byte z/Architecture instruction as one WORD and two BYTE
// directives, annotating the WORD with the instruction in Go operand order.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes encoded ([encodedInstructionLength]byte) which holds the 6 big-endian instruction
// bytes.
// Takes name (string) which is the instruction mnemonic for the comment.
// Takes operands (...string) which are the instruction operands in Go operand order.
func emitRawSixBytes(e *asmgen.Emitter, encoded [encodedInstructionLength]byte, name string, operands ...string) {
	word := binary.BigEndian.Uint32(encoded[:wordByteCount])
	e.Columned(mnemonicColumnWidth, asms390x.DirectiveWord,
		fmt.Sprintf("$0x%08x // %s %s", word, name, strings.Join(operands, asmgen.OperandSeparator)))
	e.Columned(mnemonicColumnWidth, asms390x.DirectiveByte, fmt.Sprintf("$0x%02x", encoded[wordByteCount]))
	e.Columned(mnemonicColumnWidth, asms390x.DirectiveByte, fmt.Sprintf("$0x%02x", encoded[wordByteCount+1]))
}

// rxbMask computes the 4-bit z/Architecture RXB register-extension nibble for four vector
// register indices.
//
// Takes first (uint8) which is the first vector register index (0..31).
// Takes second (uint8) which is the second vector register index (0..31).
// Takes third (uint8) which is the third vector register index (0..31).
// Takes fourth (uint8) which is the fourth vector register index (0..31).
//
// Returns uint8 which is the 4-bit RXB mask.
func rxbMask(first uint8, second uint8, third uint8, fourth uint8) uint8 {
	var mask uint8
	if first >= minNonAliasingVectorRegister {
		mask |= rxbFirstBit
	}
	if second >= minNonAliasingVectorRegister {
		mask |= rxbSecondBit
	}
	if third >= minNonAliasingVectorRegister {
		mask |= rxbThirdBit
	}
	if fourth >= minNonAliasingVectorRegister {
		mask |= rxbFourthBit
	}
	return mask
}

// parseVectorRegister converts V0..V31 into its 0..31 index.
//
// Takes register (string) which is the Plan 9 vector register name.
//
// Returns uint8 which is the register index in [0, 31].
// Returns error which wraps ErrInvalidOperand when register is not V0..V31.
func parseVectorRegister(register string) (uint8, error) {
	number, ok := bodyast.RegisterInBank(s390xTables, register, "V", "V0", vectorRegisterBankSize)
	if !ok || number < 0 || number > maxVectorRegister {
		return 0, fmt.Errorf("%w: expected vector register V0-V31, got %q", ErrInvalidOperand, register)
	}
	return uint8(number), nil
}

// parseGeneralRegister converts R0..R15, or the LR and g aliases, into its 0..15
// architectural index.
//
// Takes register (string) which is the Plan 9 general register name.
//
// Returns uint8 which is the register index in [0, 15].
// Returns error which wraps ErrInvalidOperand when register is not a valid s390x general
// register.
func parseGeneralRegister(register string) (uint8, error) {
	trimmed := strings.TrimSpace(register)
	switch trimmed {
	case linkRegisterName:
		return linkRegisterNumber, nil
	case goroutinePointerName:
		return goroutinePointerNumber, nil
	default:
	}
	number, ok := bodyast.RegisterInBank(s390xTables, trimmed, "R", "R0", generalRegisterBankSize)
	if !ok || number < 0 || number > maxGeneralRegisterNumber {
		return 0, fmt.Errorf("%w: expected s390x general register R0-R15, got %q", ErrInvalidOperand, register)
	}
	return uint8(number), nil
}
