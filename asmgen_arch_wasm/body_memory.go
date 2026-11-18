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
	"strconv"

	"piko.sh/asmgen/asmwasm"
)

// LoadPointer pushes the i32 address held in an i64 pointer local.
//
// Takes pointer (string) which is the R local holding the address.
func (b *Body) LoadPointer(pointer string) {
	b.Op(asmwasm.Get, pointer)
	b.Op(asmwasm.I32WrapI64)
}

// LoadAt pushes the value at a byte offset from the address in a pointer local.
//
// Takes mnemonic (string) which is the load, such as asmwasm.V128Load or asmwasm.F64Load.
// Takes pointer (string) which is the R local holding the base address.
// Takes offset (int) which is the non-negative byte offset. A negative offset is recorded
// with Fail and emits nothing.
func (b *Body) LoadAt(mnemonic string, pointer string, offset int) {
	if offset < 0 {
		b.emitter.Fail("%s from %s at offset %d: wasm memory offsets cannot be negative", mnemonic, pointer, offset)
		return
	}
	b.LoadPointer(pointer)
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

// CountedLoop runs step while at least each elements remain in counter.
//
// After step, every pointer advances by stride bytes and counter falls by each. Branching
// to label from step leaves the loop.
//
// Takes label (string) which names the scope that leaves the loop. The loop scope is
// named label+"_next".
// Takes counter (string) which is the R local holding the unsigned count of elements
// remaining.
// Takes each (int) which is the positive number of elements one iteration consumes.
// Takes stride (int) which is the non-negative number of bytes each pointer advances.
// Takes pointers ([]string) which are the R locals to advance.
// Takes step (func()) which emits one iteration's work.
func (b *Body) CountedLoop(label string, counter string, each int, stride int, pointers []string, step func()) {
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
