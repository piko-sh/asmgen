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

package asmgen_arch_wasm

import (
	"math"
	"strconv"

	"piko.sh/asmgen/asmwasm"
)

const (
	// zeroImmediate is the "$0" placeholder operand required by V128Store.
	zeroImmediate = "$0"
)

// LoadPointer pushes the i32 address held in an i64 pointer local.
//
// Takes pointer (string) which is the R local holding the address.
func (b *Body) LoadPointer(pointer string) {
	b.Op(asmwasm.Get, pointer)
	b.Op(asmwasm.I32WrapI64)
}

// LoadAt emits a load from a pointer local plus a byte offset.
//
// An offset outside the unsigned 32-bit range records a failure and emits nothing.
//
// Takes mnemonic (string) which is the load, such as asmwasm.V128Load or asmwasm.F64Load.
// Takes pointer (string) which is the R local holding the base address.
// Takes offset (int) which is the byte offset in [0, 4294967295].
func (b *Body) LoadAt(mnemonic string, pointer string, offset int) {
	if offset < 0 || int64(offset) > math.MaxUint32 {
		b.emitter.Fail("%s from %s at offset %d: wasm memory offset must be in [0, %d]",
			mnemonic, pointer, offset, uint64(math.MaxUint32))
		return
	}
	b.LoadPointer(pointer)
	b.Op(mnemonic, Immediate(offset))
}

// StoreAt emits a store to a pointer local plus a byte offset.
//
// A nil callback or an offset outside the unsigned 32-bit range records a failure and
// emits nothing. V128Store uses the operand pair "$0, $offset".
//
// Takes mnemonic (string) which is the store, such as asmwasm.V128Store or
// asmwasm.F64Store.
// Takes pointer (string) which is the R local holding the base address.
// Takes offset (int) which is the byte offset in [0, 4294967295].
// Takes value (func()) which pushes the value to store.
func (b *Body) StoreAt(mnemonic string, pointer string, offset int, value func()) {
	if value == nil {
		b.emitter.Fail("%s to %s requires a non-nil value callback", mnemonic, pointer)
		return
	}
	if offset < 0 || int64(offset) > math.MaxUint32 {
		b.emitter.Fail("%s to %s at offset %d: wasm memory offset must be in [0, %d]",
			mnemonic, pointer, offset, uint64(math.MaxUint32))
		return
	}
	b.LoadPointer(pointer)
	value()
	if mnemonic == asmwasm.V128Store {
		b.Op(mnemonic, zeroImmediate, Immediate(offset))
		return
	}
	b.Op(mnemonic, Immediate(offset))
}

// Step adds a signed immediate to an i64 local in place.
//
// Takes local (string) which is the R local to update.
// Takes amount (int) which is the value to add.
func (b *Body) Step(local string, amount int) {
	if amount == 0 {
		return
	}
	operation := asmwasm.I64Add
	magnitude := strconv.Itoa(amount)
	if amount < 0 {
		operation = asmwasm.I64Sub
		magnitude = strconv.FormatUint(uint64(-int64(amount)), 10)
	}
	b.Op(asmwasm.Get, local)
	b.Op(asmwasm.I64Const, immediatePrefix+magnitude)
	b.Op(operation)
	b.Op(asmwasm.Set, local)
}

// CountedLoop emits a loop over complete groups of elements.
//
// Each iteration advances the pointers by stride bytes and reduces counter by each.
// Branch to label to exit or to label+"_next" to restart before the pointer and counter
// updates. A nil step records a failure and emits nothing.
//
// Takes label (string) which names the exit scope and must be non-empty.
// Takes counter (string) which is the non-empty R local holding the unsigned count of
// elements remaining.
// Takes each (int) which is the positive number of elements one iteration consumes.
// Takes stride (int) which is the non-negative number of bytes each pointer advances.
// Takes pointers ([]string) which are the R locals to advance.
// Takes step (func()) which emits the loop body once during generation.
func (b *Body) CountedLoop(label string, counter string, each int, stride int, pointers []string, step func()) {
	if !b.emitter.RequireOperands("counted loop", label, counter) {
		return
	}
	if step == nil {
		b.emitter.Fail("counted loop %q requires a non-nil step callback", label)
		return
	}
	if each <= 0 || stride < 0 {
		b.emitter.Fail("counted loop %q: each %d must be positive and stride %d non-negative", label, each, stride)
		return
	}
	b.Block(label, func() {
		b.Op(asmwasm.Get, counter)
		b.Op(asmwasm.I64Const, Immediate(each))
		b.Op(asmwasm.I64LtU)
		b.BrIf(label)
		b.Loop(label+"_next", func() {
			step()
			for _, pointer := range pointers {
				b.Step(pointer, stride)
			}
			b.Step(counter, -each)
			b.Op(asmwasm.Get, counter)
			b.Op(asmwasm.I64Const, Immediate(each))
			b.Op(asmwasm.I64GeU)
			b.BrIf(label + "_next")
		})
	})
}

// Immediate formats an integer as an immediate operand.
//
// Takes value (int) which is the immediate.
//
// Returns string such as "$16".
func Immediate(value int) string {
	return immediatePrefix + strconv.Itoa(value)
}
