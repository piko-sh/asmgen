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
	"piko.sh/asmgen/asmwasm"
)

// DivideSigned64 pushes dividend / divisor for two i64 locals with Go's semantics.
//
// A zero divisor branches to zeroLabel instead of trapping. The minimum int64 divided by
// -1 gives the minimum int64.
//
// For int32 division, sign-extend both operands into i64 locals and wrap the quotient
// with I32WrapI64.
//
// Takes dividend (string) which is the R local holding the dividend.
// Takes divisor (string) which is the R local holding the divisor.
// Takes zeroLabel (string) which names the enclosing scope taken when the divisor is
// zero.
func (b *Body) DivideSigned64(dividend string, divisor string, zeroLabel string) {
	b.branchIfZero(divisor, zeroLabel)
	b.Op(asmwasm.I64Const, Immediate(0))
	b.Op(asmwasm.Get, dividend)
	b.Op(asmwasm.I64Sub)
	b.Op(asmwasm.Get, dividend)
	b.Op(asmwasm.I64Const, Immediate(1))
	b.Op(asmwasm.Get, divisor)
	b.pushIsMinusOne(divisor)
	b.Op(asmwasm.Select)
	b.Op(asmwasm.I64DivS)
	b.pushIsMinusOne(divisor)
	b.Op(asmwasm.Select)
}

// DivideUnsigned64 pushes dividend / divisor for two unsigned i64 locals, branching to
// zeroLabel instead of trapping when the divisor is zero.
//
// Takes dividend (string) which is the R local holding the dividend.
// Takes divisor (string) which is the R local holding the divisor.
// Takes zeroLabel (string) which names the enclosing scope taken when the divisor is
// zero.
func (b *Body) DivideUnsigned64(dividend string, divisor string, zeroLabel string) {
	b.guardedBinary(asmwasm.I64DivU, dividend, divisor, zeroLabel)
}

// RemainderSigned64 pushes dividend % divisor for two i64 locals with Go's semantics.
//
// A zero divisor branches to zeroLabel instead of trapping. The result has the sign of
// the dividend, and the minimum int64 % -1 gives 0.
//
// Takes dividend (string) which is the R local holding the dividend.
// Takes divisor (string) which is the R local holding the divisor.
// Takes zeroLabel (string) which names the enclosing scope taken when the divisor is
// zero.
func (b *Body) RemainderSigned64(dividend string, divisor string, zeroLabel string) {
	b.guardedBinary(asmwasm.I64RemS, dividend, divisor, zeroLabel)
}

// RemainderUnsigned64 pushes dividend % divisor for two unsigned i64 locals, branching to
// zeroLabel instead of trapping when the divisor is zero.
//
// Takes dividend (string) which is the R local holding the dividend.
// Takes divisor (string) which is the R local holding the divisor.
// Takes zeroLabel (string) which names the enclosing scope taken when the divisor is
// zero.
func (b *Body) RemainderUnsigned64(dividend string, divisor string, zeroLabel string) {
	b.guardedBinary(asmwasm.I64RemU, dividend, divisor, zeroLabel)
}

// guardedBinary branches to zeroLabel when divisor is zero, then pushes the operation
// applied to dividend and divisor.
//
// Takes operation (string) which is the i64 division or remainder.
// Takes dividend (string) which is the R local holding the dividend.
// Takes divisor (string) which is the R local holding the divisor.
// Takes zeroLabel (string) which names the scope taken for a zero divisor.
func (b *Body) guardedBinary(operation string, dividend string, divisor string, zeroLabel string) {
	b.branchIfZero(divisor, zeroLabel)
	b.Op(asmwasm.Get, dividend)
	b.Op(asmwasm.Get, divisor)
	b.Op(operation)
}

// branchIfZero branches to label when an i64 local is zero.
//
// Takes local (string) which is the R local to test.
// Takes label (string) which names the enclosing scope to take.
func (b *Body) branchIfZero(local string, label string) {
	b.Op(asmwasm.Get, local)
	b.Op(asmwasm.I64Eqz)
	b.BrIf(label)
}

// pushIsMinusOne pushes an i32 that is 1 when an i64 local holds -1.
//
// Takes local (string) which is the R local to test.
func (b *Body) pushIsMinusOne(local string) {
	b.Op(asmwasm.Get, local)
	b.Op(asmwasm.I64Const, Immediate(-1))
	b.Op(asmwasm.I64Eq)
}
