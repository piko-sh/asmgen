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

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmppc64"
)

const (
	// vsxPrimaryOpcode is Power ISA primary opcode 60 used by XX2 and XX3 VSX instructions.
	vsxPrimaryOpcode uint32 = 60

	// vsxPrimaryShift places the 6-bit primary opcode in bits 0..5 of a 32-bit word.
	vsxPrimaryShift = 26

	// vsxXX2ExtendedShift places the 9-bit XX2 extended opcode in bits 21..29.
	vsxXX2ExtendedShift = 2

	// vsxXX3ExtendedShift places the 8-bit XX3 extended opcode in bits 21..28.
	vsxXX3ExtendedShift = 3

	// vsxTargetShift places the low 5 bits of the target register in bits 6..10.
	vsxTargetShift = 21

	// vsxFirstSourceShift places the low 5 bits of the first source register in bits 11..15.
	vsxFirstSourceShift = 16

	// vsxSecondSourceShift places the low 5 bits of the second source register in bits
	// 16..20.
	vsxSecondSourceShift = 11

	// vsxLowRegisterMask extracts the low 5 bits of a 6-bit VSX register number.
	vsxLowRegisterMask uint32 = 31

	// vsxHighBitMask extracts bit 5 of a 6-bit VSX register number.
	vsxHighBitMask uint32 = 32

	// vsxFirstSourceHighShift moves bit 5 of the first source register to bit 29.
	vsxFirstSourceHighShift = 3

	// vsxSecondSourceHighShift moves bit 5 of the second source register to bit 30.
	vsxSecondSourceHighShift = 4

	// vsxTargetHighShift moves bit 5 of the target register to bit 31.
	vsxTargetHighShift = 5

	// maximumXX3ExtendedOpcode is the largest 8-bit extended opcode for XX3-form
	// instructions.
	maximumXX3ExtendedOpcode uint32 = 255

	// maximumXX2ExtendedOpcode is the largest 9-bit extended opcode for XX2-form
	// instructions.
	maximumXX2ExtendedOpcode uint32 = 511

	// extendedOpcodeXVADDDP is the XX3 extended opcode for xvadddp.
	extendedOpcodeXVADDDP uint32 = 96

	// extendedOpcodeXVSUBDP is the XX3 extended opcode for xvsubdp.
	extendedOpcodeXVSUBDP uint32 = 104

	// extendedOpcodeXVMULDP is the XX3 extended opcode for xvmuldp.
	extendedOpcodeXVMULDP uint32 = 112

	// extendedOpcodeXVDIVDP is the XX3 extended opcode for xvdivdp.
	extendedOpcodeXVDIVDP uint32 = 120

	// extendedOpcodeXVMADDADP is the XX3 extended opcode for xvmaddadp.
	extendedOpcodeXVMADDADP uint32 = 97

	// extendedOpcodeXVMAXDP is the XX3 extended opcode for xvmaxdp.
	extendedOpcodeXVMAXDP uint32 = 224

	// extendedOpcodeXVMINDP is the XX3 extended opcode for xvmindp.
	extendedOpcodeXVMINDP uint32 = 232

	// extendedOpcodeXVSQRTDP is the XX2 extended opcode for xvsqrtdp.
	extendedOpcodeXVSQRTDP uint32 = 203

	// extendedOpcodeXVADDSP is the XX3 extended opcode for xvaddsp.
	extendedOpcodeXVADDSP uint32 = 64

	// extendedOpcodeXVSUBSP is the XX3 extended opcode for xvsubsp.
	extendedOpcodeXVSUBSP uint32 = 72

	// extendedOpcodeXVMULSP is the XX3 extended opcode for xvmulsp.
	extendedOpcodeXVMULSP uint32 = 80

	// extendedOpcodeXVDIVSP is the XX3 extended opcode for xvdivsp.
	extendedOpcodeXVDIVSP uint32 = 88

	// extendedOpcodeXVMADDASP is the XX3 extended opcode for xvmaddasp.
	extendedOpcodeXVMADDASP uint32 = 65

	// extendedOpcodeXVMAXSP is the XX3 extended opcode for xvmaxsp.
	extendedOpcodeXVMAXSP uint32 = 192

	// extendedOpcodeXVMINSP is the XX3 extended opcode for xvminsp.
	extendedOpcodeXVMINSP uint32 = 200

	// extendedOpcodeXVSQRTSP is the XX2 extended opcode for xvsqrtsp.
	extendedOpcodeXVSQRTSP uint32 = 139
)

// EmitXVADDDP emits a 2x float64 vector add (xvadddp target, firstSource, secondSource)
// as a portable WORD directive.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source VSX register (VS0-VS63, F0-F31 or
// V0-V31).
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the destination VSX register receiving firstSource +
// secondSource.
func (*PPC64Arch) EmitXVADDDP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVADDDP", extendedOpcodeXVADDDP, firstSource, secondSource, target)
}

// EmitXVSUBDP emits a 2x float64 vector subtract computing target = firstSource -
// secondSource.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the minuend VSX register.
// Takes secondSource (string) which is the subtrahend VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVSUBDP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVSUBDP", extendedOpcodeXVSUBDP, firstSource, secondSource, target)
}

// EmitXVMULDP emits a 2x float64 vector multiply computing target = firstSource *
// secondSource.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source VSX register.
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVMULDP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVMULDP", extendedOpcodeXVMULDP, firstSource, secondSource, target)
}

// EmitXVDIVDP emits a 2x float64 vector divide computing target = firstSource /
// secondSource.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the dividend VSX register.
// Takes secondSource (string) which is the divisor VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVDIVDP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVDIVDP", extendedOpcodeXVDIVDP, firstSource, secondSource, target)
}

// EmitXVMADDADP emits a 2x float64 fused multiply-add computing target =
// firstSource*secondSource + target.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first multiplicand VSX register.
// Takes secondSource (string) which is the second multiplicand VSX register.
// Takes target (string) which is the accumulator and destination VSX register.
func (*PPC64Arch) EmitXVMADDADP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVMADDADP", extendedOpcodeXVMADDADP, firstSource, secondSource, target)
}

// EmitXVMAXDP emits a 2x float64 vector maximum.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source VSX register.
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVMAXDP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVMAXDP", extendedOpcodeXVMAXDP, firstSource, secondSource, target)
}

// EmitXVMINDP emits a 2x float64 vector minimum.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source VSX register.
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVMINDP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVMINDP", extendedOpcodeXVMINDP, firstSource, secondSource, target)
}

// EmitXVSQRTDP emits a 2x float64 vector square root.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVSQRTDP(e *asmgen.Emitter, source string, target string) {
	emitXX2(e, "XVSQRTDP", extendedOpcodeXVSQRTDP, source, target)
}

// EmitXVADDSP emits a 4x float32 vector add.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source VSX register.
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVADDSP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVADDSP", extendedOpcodeXVADDSP, firstSource, secondSource, target)
}

// EmitXVSUBSP emits a 4x float32 vector subtract computing target = firstSource -
// secondSource.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the minuend VSX register.
// Takes secondSource (string) which is the subtrahend VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVSUBSP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVSUBSP", extendedOpcodeXVSUBSP, firstSource, secondSource, target)
}

// EmitXVMULSP emits a 4x float32 vector multiply.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source VSX register.
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVMULSP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVMULSP", extendedOpcodeXVMULSP, firstSource, secondSource, target)
}

// EmitXVDIVSP emits a 4x float32 vector divide computing target = firstSource /
// secondSource.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the dividend VSX register.
// Takes secondSource (string) which is the divisor VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVDIVSP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVDIVSP", extendedOpcodeXVDIVSP, firstSource, secondSource, target)
}

// EmitXVMADDASP emits a 4x float32 fused multiply-add computing target =
// firstSource*secondSource + target.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first multiplicand VSX register.
// Takes secondSource (string) which is the second multiplicand VSX register.
// Takes target (string) which is the accumulator and destination VSX register.
func (*PPC64Arch) EmitXVMADDASP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVMADDASP", extendedOpcodeXVMADDASP, firstSource, secondSource, target)
}

// EmitXVMAXSP emits a 4x float32 vector maximum.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source VSX register.
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVMAXSP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVMAXSP", extendedOpcodeXVMAXSP, firstSource, secondSource, target)
}

// EmitXVMINSP emits a 4x float32 vector minimum.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes firstSource (string) which is the first source VSX register.
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVMINSP(e *asmgen.Emitter, firstSource string, secondSource string, target string) {
	emitXX3(e, "XVMINSP", extendedOpcodeXVMINSP, firstSource, secondSource, target)
}

// EmitXVSQRTSP emits a 4x float32 vector square root.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source VSX register.
// Takes target (string) which is the destination VSX register.
func (*PPC64Arch) EmitXVSQRTSP(e *asmgen.Emitter, source string, target string) {
	emitXX2(e, "XVSQRTSP", extendedOpcodeXVSQRTSP, source, target)
}

// EncodeXX3 encodes a 3-register Power ISA XX3-form VSX instruction word.
//
// Takes extendedOpcode (uint32) which is the 8-bit XX3 extended opcode (bits 21..28).
// Takes firstSource (string) which is the first source VSX register (VS0-VS63, F0-F31 or
// V0-V31).
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the target VSX register.
//
// Returns uint32 which is the 32-bit encoded instruction word.
// Returns error which wraps ErrInvalidExtendedOpcode when the extended opcode exceeds 8
// bits, or ErrInvalidRegister when any register name is invalid.
func EncodeXX3(extendedOpcode uint32, firstSource string, secondSource string, target string) (uint32, error) {
	if extendedOpcode > maximumXX3ExtendedOpcode {
		return 0, fmt.Errorf("%w: XX3 extended opcode %d exceeds %d", ErrInvalidExtendedOpcode, extendedOpcode, maximumXX3ExtendedOpcode)
	}
	firstIndex, err := parseVectorScalarRegister(firstSource)
	if err != nil {
		return 0, err
	}
	secondIndex, err := parseVectorScalarRegister(secondSource)
	if err != nil {
		return 0, err
	}
	targetIndex, err := parseVectorScalarRegister(target)
	if err != nil {
		return 0, err
	}
	opcode := vsxPrimaryOpcode<<vsxPrimaryShift | extendedOpcode<<vsxXX3ExtendedShift
	return opcode |
		(targetIndex&vsxLowRegisterMask)<<vsxTargetShift |
		(firstIndex&vsxLowRegisterMask)<<vsxFirstSourceShift |
		(secondIndex&vsxLowRegisterMask)<<vsxSecondSourceShift |
		(firstIndex&vsxHighBitMask)>>vsxFirstSourceHighShift |
		(secondIndex&vsxHighBitMask)>>vsxSecondSourceHighShift |
		(targetIndex&vsxHighBitMask)>>vsxTargetHighShift, nil
}

// EncodeXX2 encodes a 2-register Power ISA XX2-form VSX instruction word.
//
// Takes extendedOpcode (uint32) which is the 9-bit XX2 extended opcode (bits 21..29).
// Takes source (string) which is the source VSX register (VS0-VS63, F0-F31 or V0-V31).
// Takes target (string) which is the target VSX register.
//
// Returns uint32 which is the 32-bit encoded instruction word.
// Returns error which wraps ErrInvalidExtendedOpcode when the extended opcode exceeds 9
// bits, or ErrInvalidRegister when any register name is invalid.
func EncodeXX2(extendedOpcode uint32, source string, target string) (uint32, error) {
	if extendedOpcode > maximumXX2ExtendedOpcode {
		return 0, fmt.Errorf("%w: XX2 extended opcode %d exceeds %d", ErrInvalidExtendedOpcode, extendedOpcode, maximumXX2ExtendedOpcode)
	}
	sourceIndex, err := parseVectorScalarRegister(source)
	if err != nil {
		return 0, err
	}
	targetIndex, err := parseVectorScalarRegister(target)
	if err != nil {
		return 0, err
	}
	opcode := vsxPrimaryOpcode<<vsxPrimaryShift | extendedOpcode<<vsxXX2ExtendedShift
	return opcode |
		(targetIndex&vsxLowRegisterMask)<<vsxTargetShift |
		(sourceIndex&vsxLowRegisterMask)<<vsxSecondSourceShift |
		(sourceIndex&vsxHighBitMask)>>vsxSecondSourceHighShift |
		(targetIndex&vsxHighBitMask)>>vsxTargetHighShift, nil
}

// emitXX3 encodes an XX3-form VSX instruction and emits it as a commented WORD directive.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes name (string) which is the mnemonic name for comments and error messages.
// Takes extendedOpcode (uint32) which is the XX3 extended opcode.
// Takes firstSource (string) which is the first source VSX register.
// Takes secondSource (string) which is the second source VSX register.
// Takes target (string) which is the target VSX register.
func emitXX3(e *asmgen.Emitter, name string, extendedOpcode uint32, firstSource string, secondSource string, target string) {
	word, err := EncodeXX3(extendedOpcode, firstSource, secondSource, target)
	if err != nil {
		e.Fail("%s: %w", name, err)
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.DirectiveWord,
		fmt.Sprintf("$0x%08x // %s %s, %s, %s", word, name, firstSource, secondSource, target))
}

// emitXX2 encodes an XX2-form VSX instruction and emits it as a commented WORD directive.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes name (string) which is the mnemonic name for comments and error messages.
// Takes extendedOpcode (uint32) which is the XX2 extended opcode.
// Takes source (string) which is the source VSX register.
// Takes target (string) which is the target VSX register.
func emitXX2(e *asmgen.Emitter, name string, extendedOpcode uint32, source string, target string) {
	word, err := EncodeXX2(extendedOpcode, source, target)
	if err != nil {
		e.Fail("%s: %w", name, err)
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.DirectiveWord,
		fmt.Sprintf("$0x%08x // %s %s, %s", word, name, source, target))
}
