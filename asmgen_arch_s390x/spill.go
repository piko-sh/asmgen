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

	"piko.sh/asmgen"
	"piko.sh/asmgen/asms390x"
	"piko.sh/asmgen/internal/bodyast"
)

const (
	// minNonAliasingVectorRegister is V16, the first s390x vector register that does not
	// alias F0-F15.
	minNonAliasingVectorRegister = 16

	// maxVectorRegister is V31, the highest s390x vector register index.
	maxVectorRegister = 31

	// spillSlotSize is the width in bytes of one 64-bit stack spill slot.
	spillSlotSize = 8

	// maxDoublewordLane is the highest valid 64-bit lane index (0 or 1) in a 128-bit vector
	// register.
	maxDoublewordLane = 1
)

// SpillFrame allocates named 8-byte stack spill slots relative to the hardware stack
// pointer R15 for framed s390x handlers.
//
// In framed s390x functions, 0(R15) stores the saved LR, and any outgoing Go call
// arguments occupy 8(R15) upwards. Pass baseOffset = 8 for non-calling framed handlers,
// or 8 + maxCallArgumentBytes (rounded up to 8) for handlers that issue CALL
// instructions. The handler's TEXT frame must declare at least LocalsSize bytes of locals
// so every slot lies inside the frame.
type SpillFrame struct {
	// offsets maps each allocated slot name to its R15-relative byte offset.
	offsets map[string]int

	// baseOffset is the starting R15 offset (>= 8, above the saved LR slot).
	baseOffset int

	// nextOffset is the next free R15-relative byte offset.
	nextOffset int
}

// NewSpillFrame creates an empty spill frame above the saved link register at 0(R15).
//
// Takes baseOffset (int) which is the starting R15 offset (>= 8 and multiple of 8).
//
// Returns *SpillFrame which is ready to allocate spill slots.
// Returns error which wraps asmgen.ErrInvalidFrame when baseOffset is below 8 or
// unaligned.
func NewSpillFrame(baseOffset int) (*SpillFrame, error) {
	if baseOffset < spillSlotSize || baseOffset%spillSlotSize != 0 {
		return nil, fmt.Errorf("%w: spill frame base offset %d must be at least %d (above saved LR) and a multiple of %d",
			asmgen.ErrInvalidFrame, baseOffset, spillSlotSize, spillSlotSize)
	}
	return &SpillFrame{
		offsets:    make(map[string]int),
		baseOffset: baseOffset,
		nextOffset: baseOffset,
	}, nil
}

// Allocate reserves a named 8-byte spill slot in the frame.
//
// Initialise the frame with NewSpillFrame. Allocating a new slot on a zero-value frame
// panics because the slot map is nil.
//
// Takes name (string) which uniquely identifies the spill slot.
//
// Returns int which is the R15-relative byte offset assigned to name.
// Returns error which wraps ErrInvalidSpillSlot when name is empty or already allocated.
func (f *SpillFrame) Allocate(name string) (int, error) {
	if name == "" {
		return 0, fmt.Errorf("%w: spill slot name is empty", ErrInvalidSpillSlot)
	}
	if _, exists := f.offsets[name]; exists {
		return 0, fmt.Errorf("%w: spill slot %q already allocated", ErrInvalidSpillSlot, name)
	}
	offset := f.nextOffset
	f.offsets[name] = offset
	f.nextOffset += spillSlotSize
	return offset, nil
}

// Offset returns the R15-relative byte offset of a previously allocated spill slot.
//
// Takes name (string) which identifies the spill slot.
//
// Returns int which is the R15-relative byte offset.
// Returns error which wraps ErrInvalidSpillSlot when name has not been allocated.
func (f *SpillFrame) Offset(name string) (int, error) {
	offset, exists := f.offsets[name]
	if !exists {
		return 0, fmt.Errorf("%w: spill slot %q is not allocated", ErrInvalidSpillSlot, name)
	}
	return offset, nil
}

// Operand formats the hardware stack-pointer Plan 9 memory operand (such as "8(R15)") for
// name.
//
// Takes name (string) which identifies the spill slot.
//
// Returns string which is the Plan 9 R15-relative memory operand.
// Returns error which wraps ErrInvalidSpillSlot when name has not been allocated.
func (f *SpillFrame) Operand(name string) (string, error) {
	offset, err := f.Offset(name)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(offset) + "(" + hardwareStackPointerName + ")", nil
}

// Size returns the total bytes occupied by all allocated spill slots.
//
// Returns int which is a multiple of 8 bytes.
func (f *SpillFrame) Size() int {
	return f.nextOffset - f.baseOffset
}

// LocalsSize returns the minimum TEXT frame locals size that holds every allocated slot,
// counting the outgoing argument area below baseOffset but not the saved LR at 0(R15).
//
// Returns int which is the smallest locals size, such as the 16 in a $16-0 TEXT frame,
// that keeps every slot inside the frame.
func (f *SpillFrame) LocalsSize() int {
	return f.nextOffset - spillSlotSize
}

// Store emits MOVD register, <offset>(R15) for the named spill slot.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes register (string) which holds the 64-bit value to spill.
// Takes name (string) which names the allocated spill slot.
func (f *SpillFrame) Store(e *asmgen.Emitter, register string, name string) {
	if !e.RequireOperands("spill store", register) {
		return
	}
	operand, err := f.Operand(name)
	if err != nil {
		e.Fail("spill store: %w", err)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, register+asmgen.OperandSeparator+operand)
}

// Load emits MOVD <offset>(R15), register for the named spill slot.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes name (string) which names the allocated spill slot.
// Takes register (string) which receives the restored 64-bit value.
func (f *SpillFrame) Load(e *asmgen.Emitter, name string, register string) {
	if !e.RequireOperands("spill load", register) {
		return
	}
	operand, err := f.Operand(name)
	if err != nil {
		e.Fail("spill load: %w", err)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, operand+asmgen.OperandSeparator+register)
}

// SpillToVectorRegister copies a 64-bit general register into lane 0 or 1 of a
// non-aliasing vector register (V16-V31) using VLVGG.
//
// Go treats every vector register as clobbered by a call, so the spilled value does not
// survive a CALL. Use a SpillFrame slot across calls.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes generalRegister (string) which is the source general register.
// Takes vectorRegister (string) which must be V16 through V31 (does not alias F0-F15).
// Takes lane (int) which is 0 (high 64 bits) or 1 (low 64 bits).
func (*S390XArch) SpillToVectorRegister(e *asmgen.Emitter, generalRegister string, vectorRegister string, lane int) {
	if !e.RequireOperands("SpillToVectorRegister", generalRegister) {
		return
	}
	if !isNonAliasingVectorRegister(vectorRegister) {
		e.Fail("SpillToVectorRegister requires a non-aliasing vector register V16-V31, got %q", vectorRegister)
		return
	}
	if lane < 0 || lane > maxDoublewordLane {
		e.Fail("SpillToVectorRegister lane %d out of range [0, 1]", lane)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationVectorLoadFromGeneralDoubleword,
		"$"+strconv.Itoa(lane)+asmgen.OperandSeparator+generalRegister+asmgen.OperandSeparator+vectorRegister)
}

// RestoreFromVectorRegister copies lane 0 or 1 of a non-aliasing vector register
// (V16-V31) back into a 64-bit general register using VLGVG.
//
// The value must have been spilled after the last CALL, because Go treats every vector
// register as clobbered by a call.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes vectorRegister (string) which must be V16 through V31.
// Takes lane (int) which is 0 (high 64 bits) or 1 (low 64 bits).
// Takes generalRegister (string) which receives the restored 64-bit value.
func (*S390XArch) RestoreFromVectorRegister(e *asmgen.Emitter, vectorRegister string, lane int, generalRegister string) {
	if !e.RequireOperands("RestoreFromVectorRegister", generalRegister) {
		return
	}
	if !isNonAliasingVectorRegister(vectorRegister) {
		e.Fail("RestoreFromVectorRegister requires a non-aliasing vector register V16-V31, got %q", vectorRegister)
		return
	}
	if lane < 0 || lane > maxDoublewordLane {
		e.Fail("RestoreFromVectorRegister lane %d out of range [0, 1]", lane)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationVectorExtractToGeneralDoubleword,
		"$"+strconv.Itoa(lane)+asmgen.OperandSeparator+vectorRegister+asmgen.OperandSeparator+generalRegister)
}

// isNonAliasingVectorRegister reports whether register names V16 through V31.
//
// Takes register (string) which is the candidate vector register name.
//
// Returns bool which is true for V16 through V31.
func isNonAliasingVectorRegister(register string) bool {
	number, ok := bodyast.RegisterInBank(s390xTables, register, "V", "V0", vectorRegisterBankSize)
	return ok && number >= minNonAliasingVectorRegister && number <= maxVectorRegister
}
