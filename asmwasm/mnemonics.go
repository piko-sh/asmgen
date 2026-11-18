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

// Package asmwasm exports Go assembler WebAssembly mnemonics and register names.
package asmwasm

const (
	// RegisterStackPointer is the Go stack pointer, an i32 global cached in a local.
	RegisterStackPointer = "SP"
)

const (
	// Call is the Go CALL pseudo-instruction, allowed only outside Block, Loop and If
	// scopes.
	Call = "CALL"

	// Return is the Go RET pseudo-instruction, which pops the Go frame and returns to the
	// caller.
	Return = "RET"

	// MoveWord is the Go MOVD pseudo-instruction, which copies 8 bytes between a register
	// and memory.
	MoveWord = "MOVD"
)

const (
	// Block opens a block whose branches continue after its End.
	Block = "Block"

	// Loop opens a loop whose branches restart it.
	Loop = "Loop"

	// If pops an i32 and runs its body when the value is non-zero.
	If = "If"

	// Else starts the alternative body of the innermost If.
	Else = "Else"

	// End closes the innermost Block, Loop or If.
	End = "End"

	// Br branches unconditionally to the enclosing scope at the given relative depth.
	Br = "Br"

	// BrIf pops an i32 and branches to the enclosing scope at the given depth when it is
	// non-zero.
	BrIf = "BrIf"

	// Unreachable traps unconditionally.
	Unreachable = "Unreachable"

	// Nop does nothing.
	Nop = "Nop"

	// Drop discards the value on top of the stack.
	Drop = "Drop"

	// Select pops a condition and two values and keeps the first when the condition is
	// non-zero.
	Select = "Select"
)

const (
	// Get pushes the value of a register local (R0 to R15 are i64, F0 to F15 f32, F16 to F31
	// f64, V0 to V15 v128, SP is i32).
	Get = "Get"

	// Set pops the top of the stack into a register local.
	Set = "Set"

	// Tee stores the top of the stack into a register local without popping it.
	Tee = "Tee"
)

const (
	// I32Const pushes a 32-bit integer immediate.
	I32Const = "I32Const"

	// I64Const pushes a 64-bit integer immediate.
	I64Const = "I64Const"

	// F32Const pushes a float32 immediate written as a float literal, such as $(0.0).
	F32Const = "F32Const"

	// F64Const pushes a float64 immediate written as a float literal, such as $(0.0).
	F64Const = "F64Const"

	// V128Const pushes a 128-bit immediate written as two operands, the low then the high 64
	// bits.
	V128Const = "V128Const"
)

const (
	// I32Load loads 4 bytes as an i32.
	I32Load = "I32Load"

	// I64Load loads 8 bytes as an i64.
	I64Load = "I64Load"

	// F32Load loads a float32.
	F32Load = "F32Load"

	// F64Load loads a float64.
	F64Load = "F64Load"

	// I32Load8U loads 1 byte zero-extended to i32.
	I32Load8U = "I32Load8U"

	// I32Load8S loads 1 byte sign-extended to i32.
	I32Load8S = "I32Load8S"

	// I32Load16U loads 2 bytes zero-extended to i32.
	I32Load16U = "I32Load16U"

	// I32Load16S loads 2 bytes sign-extended to i32.
	I32Load16S = "I32Load16S"

	// I64Load8U loads 1 byte zero-extended to i64.
	I64Load8U = "I64Load8U"

	// I64Load8S loads 1 byte sign-extended to i64.
	I64Load8S = "I64Load8S"

	// I64Load16U loads 2 bytes zero-extended to i64.
	I64Load16U = "I64Load16U"

	// I64Load16S loads 2 bytes sign-extended to i64.
	I64Load16S = "I64Load16S"

	// I64Load32U loads 4 bytes zero-extended to i64.
	I64Load32U = "I64Load32U"

	// I64Load32S loads 4 bytes sign-extended to i64.
	I64Load32S = "I64Load32S"

	// I32Store stores an i32 as 4 bytes.
	I32Store = "I32Store"

	// I64Store stores an i64 as 8 bytes.
	I64Store = "I64Store"

	// F32Store stores a float32.
	F32Store = "F32Store"

	// F64Store stores a float64.
	F64Store = "F64Store"

	// I32Store8 stores the low byte of an i32.
	I32Store8 = "I32Store8"

	// I32Store16 stores the low 2 bytes of an i32.
	I32Store16 = "I32Store16"

	// I64Store8 stores the low byte of an i64.
	I64Store8 = "I64Store8"

	// I64Store16 stores the low 2 bytes of an i64.
	I64Store16 = "I64Store16"

	// I64Store32 stores the low 4 bytes of an i64.
	I64Store32 = "I64Store32"

	// MemoryCopy copies a byte range within linear memory (destination, source and length on
	// the stack).
	MemoryCopy = "MemoryCopy"

	// MemoryFill fills a byte range of linear memory with a byte value.
	MemoryFill = "MemoryFill"
)

const (
	// I32Add adds i32 values.
	I32Add = "I32Add"

	// I32Sub subtracts i32 values.
	I32Sub = "I32Sub"

	// I32Mul multiplies i32 values.
	I32Mul = "I32Mul"

	// I32DivS divides signed i32 values, truncating towards zero.
	//
	// It traps on a zero divisor and on the minimum int32 divided by -1. Wasm traps cannot
	// be recovered as Go panics. Body.DivideSigned64 handles both cases with an explicit
	// zero-divisor branch and Go overflow semantics.
	I32DivS = "I32DivS"

	// I32DivU divides unsigned i32 values.
	//
	// It traps on a zero divisor. Body.DivideUnsigned64 branches on zero instead of
	// trapping.
	I32DivU = "I32DivU"

	// I32RemS takes the signed remainder of i32 values, with the sign of the dividend.
	//
	// It traps on a zero divisor. The minimum int32 % -1 gives 0 as in Go.
	I32RemS = "I32RemS"

	// I32RemU takes the unsigned remainder of i32 values.
	//
	// It traps on a zero divisor.
	I32RemU = "I32RemU"

	// I32And ands i32 values.
	I32And = "I32And"

	// I32Or ors i32 values.
	I32Or = "I32Or"

	// I32Xor exclusive-ors i32 values.
	I32Xor = "I32Xor"

	// I32Shl shifts left i32 values.
	//
	// The count is taken modulo 32, so a count of 32 or more does not give 0 as Go's <<
	// does.
	I32Shl = "I32Shl"

	// I32ShrS shifts right arithmetically i32 values.
	//
	// The count is taken modulo 32, so a count of 32 or more does not fill with the sign bit
	// as Go's >> does.
	I32ShrS = "I32ShrS"

	// I32ShrU shifts right logically i32 values.
	//
	// The count is taken modulo 32, so a count of 32 or more does not give 0 as Go's >>
	// does.
	I32ShrU = "I32ShrU"

	// I32Rotl rotates an i32 left, taking the count modulo 32.
	I32Rotl = "I32Rotl"

	// I32Rotr rotates an i32 right, taking the count modulo 32.
	I32Rotr = "I32Rotr"

	// I32Eqz tests for zero, giving an i32, i32 values.
	I32Eqz = "I32Eqz"

	// I32Eq compares for equality, giving an i32, i32 values.
	I32Eq = "I32Eq"

	// I32Ne compares for inequality, giving an i32, i32 values.
	I32Ne = "I32Ne"

	// I32LtS compares signed less-than, giving an i32, i32 values.
	I32LtS = "I32LtS"

	// I32LtU compares unsigned less-than, giving an i32, i32 values.
	I32LtU = "I32LtU"

	// I32GtS compares signed greater-than, giving an i32, i32 values.
	I32GtS = "I32GtS"

	// I32GtU compares unsigned greater-than, giving an i32, i32 values.
	I32GtU = "I32GtU"

	// I32LeS compares signed less-or-equal, giving an i32, i32 values.
	I32LeS = "I32LeS"

	// I32LeU compares unsigned less-or-equal, giving an i32, i32 values.
	I32LeU = "I32LeU"

	// I32GeS compares signed greater-or-equal, giving an i32, i32 values.
	I32GeS = "I32GeS"

	// I32GeU compares unsigned greater-or-equal, giving an i32, i32 values.
	I32GeU = "I32GeU"

	// I64Add adds i64 values.
	I64Add = "I64Add"

	// I64Sub subtracts i64 values.
	I64Sub = "I64Sub"

	// I64Mul multiplies i64 values.
	I64Mul = "I64Mul"

	// I64DivS divides signed i64 values, truncating towards zero.
	//
	// It traps on a zero divisor and on the minimum int64 divided by -1. Wasm traps cannot
	// be recovered as Go panics. Body.DivideSigned64 handles both cases with an explicit
	// zero-divisor branch and Go overflow semantics.
	I64DivS = "I64DivS"

	// I64DivU divides unsigned i64 values.
	//
	// It traps on a zero divisor. Body.DivideUnsigned64 branches on zero instead of
	// trapping.
	I64DivU = "I64DivU"

	// I64RemS takes the signed remainder of i64 values, with the sign of the dividend.
	//
	// It traps on a zero divisor. The minimum int64 % -1 gives 0 as in Go.
	I64RemS = "I64RemS"

	// I64RemU takes the unsigned remainder of i64 values.
	//
	// It traps on a zero divisor.
	I64RemU = "I64RemU"

	// I64And ands i64 values.
	I64And = "I64And"

	// I64Or ors i64 values.
	I64Or = "I64Or"

	// I64Xor exclusive-ors i64 values.
	I64Xor = "I64Xor"

	// I64Shl shifts left i64 values.
	//
	// The count is taken modulo 64, so a count of 64 or more does not give 0 as Go's <<
	// does.
	I64Shl = "I64Shl"

	// I64ShrS shifts right arithmetically i64 values.
	//
	// The count is taken modulo 64, so a count of 64 or more does not fill with the sign bit
	// as Go's >> does.
	I64ShrS = "I64ShrS"

	// I64ShrU shifts right logically i64 values.
	//
	// The count is taken modulo 64, so a count of 64 or more does not give 0 as Go's >>
	// does.
	I64ShrU = "I64ShrU"

	// I64Rotl rotates an i64 left, taking the count modulo 64.
	I64Rotl = "I64Rotl"

	// I64Rotr rotates an i64 right, taking the count modulo 64.
	I64Rotr = "I64Rotr"

	// I64Eqz tests for zero, giving an i32, i64 values.
	I64Eqz = "I64Eqz"

	// I64Eq compares for equality, giving an i32, i64 values.
	I64Eq = "I64Eq"

	// I64Ne compares for inequality, giving an i32, i64 values.
	I64Ne = "I64Ne"

	// I64LtS compares signed less-than, giving an i32, i64 values.
	I64LtS = "I64LtS"

	// I64LtU compares unsigned less-than, giving an i32, i64 values.
	I64LtU = "I64LtU"

	// I64GtS compares signed greater-than, giving an i32, i64 values.
	I64GtS = "I64GtS"

	// I64GtU compares unsigned greater-than, giving an i32, i64 values.
	I64GtU = "I64GtU"

	// I64LeS compares signed less-or-equal, giving an i32, i64 values.
	I64LeS = "I64LeS"

	// I64LeU compares unsigned less-or-equal, giving an i32, i64 values.
	I64LeU = "I64LeU"

	// I64GeS compares signed greater-or-equal, giving an i32, i64 values.
	I64GeS = "I64GeS"

	// I64GeU compares unsigned greater-or-equal, giving an i32, i64 values.
	I64GeU = "I64GeU"
)

const (
	// F32Add adds f32 values.
	F32Add = "F32Add"

	// F32Sub subtracts f32 values.
	F32Sub = "F32Sub"

	// F32Mul multiplies f32 values.
	F32Mul = "F32Mul"

	// F32Div divides f32 values.
	F32Div = "F32Div"

	// F32Min takes the minimum of f32 values.
	//
	// A NaN operand gives NaN and -0 orders below +0, unlike amd64 MINSD/MINSS, which return
	// the second operand when either is NaN.
	F32Min = "F32Min"

	// F32Max takes the maximum of f32 values.
	//
	// A NaN operand gives NaN and +0 orders above -0, unlike amd64 MAXSD/MAXSS, which return
	// the second operand when either is NaN.
	F32Max = "F32Max"

	// F32Sqrt takes the square root of f32 values.
	F32Sqrt = "F32Sqrt"

	// F32Abs takes the absolute value of f32 values.
	F32Abs = "F32Abs"

	// F32Neg negates f32 values.
	F32Neg = "F32Neg"

	// F32Ceil rounds an f32 up to an integral value.
	F32Ceil = "F32Ceil"

	// F32Floor rounds an f32 down to an integral value.
	F32Floor = "F32Floor"

	// F32Trunc rounds an f32 towards zero to an integral value.
	F32Trunc = "F32Trunc"

	// F32Nearest rounds an f32 to the nearest integral value, ties to even (Go's
	// math.RoundToEven, not math.Round).
	F32Nearest = "F32Nearest"

	// F32Copysign pops y then x and pushes x with the sign of y (math.Copysign(x, y)).
	F32Copysign = "F32Copysign"

	// F32Eq compares for equality, giving an i32, f32 values.
	F32Eq = "F32Eq"

	// F32Ne compares for inequality, giving an i32, f32 values.
	F32Ne = "F32Ne"

	// F32Lt compares less-than, giving an i32, f32 values.
	F32Lt = "F32Lt"

	// F32Gt compares greater-than, giving an i32, f32 values.
	F32Gt = "F32Gt"

	// F32Le compares less-or-equal, giving an i32, f32 values.
	F32Le = "F32Le"

	// F32Ge compares greater-or-equal, giving an i32, f32 values.
	F32Ge = "F32Ge"

	// F64Add adds f64 values.
	F64Add = "F64Add"

	// F64Sub subtracts f64 values.
	F64Sub = "F64Sub"

	// F64Mul multiplies f64 values.
	F64Mul = "F64Mul"

	// F64Div divides f64 values.
	F64Div = "F64Div"

	// F64Min takes the minimum of f64 values.
	//
	// A NaN operand gives NaN and -0 orders below +0, unlike amd64 MINSD/MINSS, which return
	// the second operand when either is NaN.
	F64Min = "F64Min"

	// F64Max takes the maximum of f64 values.
	//
	// A NaN operand gives NaN and +0 orders above -0, unlike amd64 MAXSD/MAXSS, which return
	// the second operand when either is NaN.
	F64Max = "F64Max"

	// F64Sqrt takes the square root of f64 values.
	F64Sqrt = "F64Sqrt"

	// F64Abs takes the absolute value of f64 values.
	F64Abs = "F64Abs"

	// F64Neg negates f64 values.
	F64Neg = "F64Neg"

	// F64Ceil rounds an f64 up to an integral value.
	F64Ceil = "F64Ceil"

	// F64Floor rounds an f64 down to an integral value.
	F64Floor = "F64Floor"

	// F64Trunc rounds an f64 towards zero to an integral value.
	F64Trunc = "F64Trunc"

	// F64Nearest rounds an f64 to the nearest integral value, ties to even (Go's
	// math.RoundToEven, not math.Round).
	F64Nearest = "F64Nearest"

	// F64Copysign pops y then x and pushes x with the sign of y (math.Copysign(x, y)).
	F64Copysign = "F64Copysign"

	// F64Eq compares for equality, giving an i32, f64 values.
	F64Eq = "F64Eq"

	// F64Ne compares for inequality, giving an i32, f64 values.
	F64Ne = "F64Ne"

	// F64Lt compares less-than, giving an i32, f64 values.
	F64Lt = "F64Lt"

	// F64Gt compares greater-than, giving an i32, f64 values.
	F64Gt = "F64Gt"

	// F64Le compares less-or-equal, giving an i32, f64 values.
	F64Le = "F64Le"

	// F64Ge compares greater-or-equal, giving an i32, f64 values.
	F64Ge = "F64Ge"
)

const (
	// I32WrapI64 truncates an i64 to its low 32 bits, as needed for every memory address.
	I32WrapI64 = "I32WrapI64"

	// I64ExtendI32U zero-extends an i32 to i64.
	I64ExtendI32U = "I64ExtendI32U"

	// I64ExtendI32S sign-extends an i32 to i64.
	I64ExtendI32S = "I64ExtendI32S"

	// F64ConvertI64S converts a signed i64 to float64.
	F64ConvertI64S = "F64ConvertI64S"

	// F64ConvertI64U converts an unsigned i64 to float64.
	F64ConvertI64U = "F64ConvertI64U"

	// F64ConvertI32S converts a signed i32 to float64.
	F64ConvertI32S = "F64ConvertI32S"

	// F64ConvertI32U converts an unsigned i32 to float64.
	F64ConvertI32U = "F64ConvertI32U"

	// F32ConvertI32S converts a signed i32 to float32.
	F32ConvertI32S = "F32ConvertI32S"

	// F32ConvertI32U converts an unsigned i32 to float32.
	F32ConvertI32U = "F32ConvertI32U"

	// F32ConvertI64S converts a signed i64 to float32.
	F32ConvertI64S = "F32ConvertI64S"

	// F32ConvertI64U converts an unsigned i64 to float32.
	F32ConvertI64U = "F32ConvertI64U"

	// I32ReinterpretF32 pushes the bits of a float32 as an i32 (math.Float32bits).
	I32ReinterpretF32 = "I32ReinterpretF32"

	// I64ReinterpretF64 pushes the bits of a float64 as an i64 (math.Float64bits).
	I64ReinterpretF64 = "I64ReinterpretF64"

	// F32ReinterpretI32 pushes the bits of an i32 as a float32 (math.Float32frombits).
	F32ReinterpretI32 = "F32ReinterpretI32"

	// F64ReinterpretI64 pushes the bits of an i64 as a float64 (math.Float64frombits).
	F64ReinterpretI64 = "F64ReinterpretI64"

	// I32Extend8S sign-extends the low byte of an i32 (int32(int8(x))).
	I32Extend8S = "I32Extend8S"

	// I32Extend16S sign-extends the low 2 bytes of an i32 (int32(int16(x))).
	I32Extend16S = "I32Extend16S"

	// I64Extend8S sign-extends the low byte of an i64 (int64(int8(x))).
	I64Extend8S = "I64Extend8S"

	// I64Extend16S sign-extends the low 2 bytes of an i64 (int64(int16(x))).
	I64Extend16S = "I64Extend16S"

	// I64Extend32S sign-extends the low 4 bytes of an i64 (int64(int32(x))).
	I64Extend32S = "I64Extend32S"

	// F64PromoteF32 widens a float32 to float64.
	F64PromoteF32 = "F64PromoteF32"

	// F32DemoteF64 narrows a float64 to float32.
	F32DemoteF64 = "F32DemoteF64"

	// I64TruncSatF64S converts a float64 to a signed i64, saturating instead of trapping.
	I64TruncSatF64S = "I64TruncSatF64S"

	// I64TruncSatF64U converts a float64 to an unsigned i64, saturating instead of trapping.
	I64TruncSatF64U = "I64TruncSatF64U"

	// I64TruncSatF32S converts a float32 to a signed i64, saturating instead of trapping.
	I64TruncSatF32S = "I64TruncSatF32S"

	// I64TruncSatF32U converts a float32 to an unsigned i64, saturating instead of trapping.
	I64TruncSatF32U = "I64TruncSatF32U"

	// I32TruncSatF64S converts a float64 to a signed i32, saturating instead of trapping.
	I32TruncSatF64S = "I32TruncSatF64S"

	// I32TruncSatF64U converts a float64 to an unsigned i32, saturating instead of trapping.
	I32TruncSatF64U = "I32TruncSatF64U"

	// I32TruncSatF32S converts a float32 to a signed i32, saturating instead of trapping.
	I32TruncSatF32S = "I32TruncSatF32S"

	// I32TruncSatF32U converts a float32 to an unsigned i32, saturating instead of trapping.
	I32TruncSatF32U = "I32TruncSatF32U"

	// I32Popcnt counts the set bits of an i32.
	I32Popcnt = "I32Popcnt"

	// I64Popcnt counts the set bits of an i64.
	I64Popcnt = "I64Popcnt"

	// I32Ctz counts the trailing zero bits of an i32, giving 32 for zero.
	I32Ctz = "I32Ctz"

	// I64Ctz counts the trailing zero bits of an i64, giving 64 for zero.
	I64Ctz = "I64Ctz"

	// I32Clz counts the leading zero bits of an i32, giving 32 for zero.
	I32Clz = "I32Clz"

	// I64Clz counts the leading zero bits of an i64, giving 64 for zero.
	I64Clz = "I64Clz"
)

const (
	// V128Load loads 16 bytes using a single offset operand.
	V128Load = "V128Load"

	// V128Store stores 16 bytes using operands $0, $offset.
	V128Store = "V128Store"

	// V128And ands two v128 values.
	V128And = "V128And"

	// V128Or ors two v128 values.
	V128Or = "V128Or"

	// V128Xor exclusive-ors two v128 values.
	V128Xor = "V128Xor"

	// V128Not inverts a v128 value.
	V128Not = "V128Not"

	// V128AnyTrue gives an i32 that is 1 when any bit of a v128 is set.
	V128AnyTrue = "V128AnyTrue"

	// I8x16Splat fills 16 byte lanes from an i32.
	I8x16Splat = "I8x16Splat"

	// I8x16Eq compares 16 byte lanes for equality.
	I8x16Eq = "I8x16Eq"

	// I8x16Bitmask gathers the top bit of each byte lane into an i32.
	I8x16Bitmask = "I8x16Bitmask"

	// I8x16Swizzle selects byte lanes by index from a second v128.
	I8x16Swizzle = "I8x16Swizzle"

	// I32x4Splat fills four i32 lanes.
	I32x4Splat = "I32x4Splat"

	// I32x4Add adds four i32 lanes.
	I32x4Add = "I32x4Add"

	// I32x4ExtractLane extracts an i32 lane using operands $0, $lane.
	I32x4ExtractLane = "I32x4ExtractLane"

	// I64x2Splat fills two i64 lanes.
	I64x2Splat = "I64x2Splat"

	// I64x2Add adds two i64 lanes.
	I64x2Add = "I64x2Add"

	// I64x2ExtractLane extracts an i64 lane using operands $0, $lane.
	I64x2ExtractLane = "I64x2ExtractLane"

	// F32x4Splat fills four float32 lanes.
	F32x4Splat = "F32x4Splat"

	// F32x4Add adds four float32 lanes.
	F32x4Add = "F32x4Add"

	// F32x4Sub subtracts four float32 lanes.
	F32x4Sub = "F32x4Sub"

	// F32x4Mul multiplies four float32 lanes.
	F32x4Mul = "F32x4Mul"

	// F32x4ExtractLane extracts a float32 lane using operands $0, $lane.
	F32x4ExtractLane = "F32x4ExtractLane"

	// F64x2Splat fills two float64 lanes.
	F64x2Splat = "F64x2Splat"

	// F64x2Add adds two float64 lanes.
	F64x2Add = "F64x2Add"

	// F64x2Sub subtracts two float64 lanes.
	F64x2Sub = "F64x2Sub"

	// F64x2Mul multiplies two float64 lanes.
	F64x2Mul = "F64x2Mul"

	// F64x2Div divides two float64 lanes.
	F64x2Div = "F64x2Div"

	// F64x2ExtractLane extracts a float64 lane using operands $0, $lane.
	F64x2ExtractLane = "F64x2ExtractLane"

	// I16x8Splat fills eight i16 lanes from a scalar.
	I16x8Splat = "I16x8Splat"

	// I8x16ExtractLaneS extracts one i8 lane with sign extension using operands $0, $lane.
	I8x16ExtractLaneS = "I8x16ExtractLaneS"

	// I8x16ExtractLaneU extracts one i8 lane with zero extension using operands $0, $lane.
	I8x16ExtractLaneU = "I8x16ExtractLaneU"

	// I8x16ReplaceLane replaces one i8 lane using operands $0, $lane.
	I8x16ReplaceLane = "I8x16ReplaceLane"

	// I16x8ExtractLaneS extracts one i16 lane with sign extension using operands $0, $lane.
	I16x8ExtractLaneS = "I16x8ExtractLaneS"

	// I16x8ExtractLaneU extracts one i16 lane with zero extension using operands $0, $lane.
	I16x8ExtractLaneU = "I16x8ExtractLaneU"

	// I16x8ReplaceLane replaces one i16 lane using operands $0, $lane.
	I16x8ReplaceLane = "I16x8ReplaceLane"

	// I32x4ReplaceLane replaces one i32 lane using operands $0, $lane.
	I32x4ReplaceLane = "I32x4ReplaceLane"

	// I64x2ReplaceLane replaces one i64 lane using operands $0, $lane.
	I64x2ReplaceLane = "I64x2ReplaceLane"

	// F32x4ReplaceLane replaces one float32 lane using operands $0, $lane.
	F32x4ReplaceLane = "F32x4ReplaceLane"

	// F64x2ReplaceLane replaces one float64 lane using operands $0, $lane.
	F64x2ReplaceLane = "F64x2ReplaceLane"

	// I8x16Ne compares 16 i8 lanes for inequality, giving all-ones or zero lanes.
	I8x16Ne = "I8x16Ne"

	// I8x16LtS compares 16 i8 lanes signed less-than, giving all-ones or zero lanes.
	I8x16LtS = "I8x16LtS"

	// I8x16LtU compares 16 i8 lanes unsigned less-than, giving all-ones or zero lanes.
	I8x16LtU = "I8x16LtU"

	// I8x16GtS compares 16 i8 lanes signed greater-than, giving all-ones or zero lanes.
	I8x16GtS = "I8x16GtS"

	// I8x16GtU compares 16 i8 lanes unsigned greater-than, giving all-ones or zero lanes.
	I8x16GtU = "I8x16GtU"

	// I8x16LeS compares 16 i8 lanes signed less-or-equal, giving all-ones or zero lanes.
	I8x16LeS = "I8x16LeS"

	// I8x16LeU compares 16 i8 lanes unsigned less-or-equal, giving all-ones or zero lanes.
	I8x16LeU = "I8x16LeU"

	// I8x16GeS compares 16 i8 lanes signed greater-or-equal, giving all-ones or zero lanes.
	I8x16GeS = "I8x16GeS"

	// I8x16GeU compares 16 i8 lanes unsigned greater-or-equal, giving all-ones or zero
	// lanes.
	I8x16GeU = "I8x16GeU"

	// I16x8Eq compares eight i16 lanes for equality, giving all-ones or zero lanes.
	I16x8Eq = "I16x8Eq"

	// I16x8Ne compares eight i16 lanes for inequality, giving all-ones or zero lanes.
	I16x8Ne = "I16x8Ne"

	// I16x8LtS compares eight i16 lanes signed less-than, giving all-ones or zero lanes.
	I16x8LtS = "I16x8LtS"

	// I16x8LtU compares eight i16 lanes unsigned less-than, giving all-ones or zero lanes.
	I16x8LtU = "I16x8LtU"

	// I16x8GtS compares eight i16 lanes signed greater-than, giving all-ones or zero lanes.
	I16x8GtS = "I16x8GtS"

	// I16x8GtU compares eight i16 lanes unsigned greater-than, giving all-ones or zero
	// lanes.
	I16x8GtU = "I16x8GtU"

	// I16x8LeS compares eight i16 lanes signed less-or-equal, giving all-ones or zero lanes.
	I16x8LeS = "I16x8LeS"

	// I16x8LeU compares eight i16 lanes unsigned less-or-equal, giving all-ones or zero
	// lanes.
	I16x8LeU = "I16x8LeU"

	// I16x8GeS compares eight i16 lanes signed greater-or-equal, giving all-ones or zero
	// lanes.
	I16x8GeS = "I16x8GeS"

	// I16x8GeU compares eight i16 lanes unsigned greater-or-equal, giving all-ones or zero
	// lanes.
	I16x8GeU = "I16x8GeU"

	// I32x4Eq compares four i32 lanes for equality, giving all-ones or zero lanes.
	I32x4Eq = "I32x4Eq"

	// I32x4Ne compares four i32 lanes for inequality, giving all-ones or zero lanes.
	I32x4Ne = "I32x4Ne"

	// I32x4LtS compares four i32 lanes signed less-than, giving all-ones or zero lanes.
	I32x4LtS = "I32x4LtS"

	// I32x4LtU compares four i32 lanes unsigned less-than, giving all-ones or zero lanes.
	I32x4LtU = "I32x4LtU"

	// I32x4GtS compares four i32 lanes signed greater-than, giving all-ones or zero lanes.
	I32x4GtS = "I32x4GtS"

	// I32x4GtU compares four i32 lanes unsigned greater-than, giving all-ones or zero lanes.
	I32x4GtU = "I32x4GtU"

	// I32x4LeS compares four i32 lanes signed less-or-equal, giving all-ones or zero lanes.
	I32x4LeS = "I32x4LeS"

	// I32x4LeU compares four i32 lanes unsigned less-or-equal, giving all-ones or zero
	// lanes.
	I32x4LeU = "I32x4LeU"

	// I32x4GeS compares four i32 lanes signed greater-or-equal, giving all-ones or zero
	// lanes.
	I32x4GeS = "I32x4GeS"

	// I32x4GeU compares four i32 lanes unsigned greater-or-equal, giving all-ones or zero
	// lanes.
	I32x4GeU = "I32x4GeU"

	// F32x4Eq compares four float32 lanes for equality, giving all-ones or zero lanes.
	F32x4Eq = "F32x4Eq"

	// F32x4Ne compares four float32 lanes for inequality, giving all-ones or zero lanes.
	F32x4Ne = "F32x4Ne"

	// F32x4Lt compares four float32 lanes less-than, giving all-ones or zero lanes.
	F32x4Lt = "F32x4Lt"

	// F32x4Gt compares four float32 lanes greater-than, giving all-ones or zero lanes.
	F32x4Gt = "F32x4Gt"

	// F32x4Le compares four float32 lanes less-or-equal, giving all-ones or zero lanes.
	F32x4Le = "F32x4Le"

	// F32x4Ge compares four float32 lanes greater-or-equal, giving all-ones or zero lanes.
	F32x4Ge = "F32x4Ge"

	// F64x2Eq compares two float64 lanes for equality, giving all-ones or zero lanes.
	F64x2Eq = "F64x2Eq"

	// F64x2Ne compares two float64 lanes for inequality, giving all-ones or zero lanes.
	F64x2Ne = "F64x2Ne"

	// F64x2Lt compares two float64 lanes less-than, giving all-ones or zero lanes.
	F64x2Lt = "F64x2Lt"

	// F64x2Gt compares two float64 lanes greater-than, giving all-ones or zero lanes.
	F64x2Gt = "F64x2Gt"

	// F64x2Le compares two float64 lanes less-or-equal, giving all-ones or zero lanes.
	F64x2Le = "F64x2Le"

	// F64x2Ge compares two float64 lanes greater-or-equal, giving all-ones or zero lanes.
	F64x2Ge = "F64x2Ge"

	// V128Andnot ands a v128 value with the inverse of a second (a &^ b).
	V128Andnot = "V128Andnot"

	// V128Bitselect picks bits from the first v128 where the third is 1 and from the second
	// where it is 0.
	V128Bitselect = "V128Bitselect"

	// F32x4DemoteF64x2Zero narrows two float64 lanes into the low float32 lanes, zeroing the
	// high two.
	F32x4DemoteF64x2Zero = "F32x4DemoteF64x2Zero"

	// F64x2PromoteLowF32x4 widens the low two float32 lanes into two float64 lanes.
	F64x2PromoteLowF32x4 = "F64x2PromoteLowF32x4"

	// I8x16Abs takes the absolute value of 16 i8 lanes.
	I8x16Abs = "I8x16Abs"

	// I8x16Neg negates 16 i8 lanes.
	I8x16Neg = "I8x16Neg"

	// I8x16Popcnt counts the set bits of 16 i8 lanes.
	I8x16Popcnt = "I8x16Popcnt"

	// I8x16AllTrue gives an i32 that is 1 when all 16 i8 lanes are non-zero.
	I8x16AllTrue = "I8x16AllTrue"

	// I8x16NarrowI16x8S narrows two vectors of eight i16 lanes into 16 i8 lanes with signed
	// saturation.
	I8x16NarrowI16x8S = "I8x16NarrowI16x8S"

	// I8x16NarrowI16x8U narrows two vectors of eight i16 lanes into 16 i8 lanes with
	// unsigned saturation.
	I8x16NarrowI16x8U = "I8x16NarrowI16x8U"

	// F32x4Ceil rounds up four float32 lanes.
	F32x4Ceil = "F32x4Ceil"

	// F32x4Floor rounds down four float32 lanes.
	F32x4Floor = "F32x4Floor"

	// F32x4Trunc rounds towards zero four float32 lanes.
	F32x4Trunc = "F32x4Trunc"

	// F32x4Nearest rounds to nearest even four float32 lanes.
	F32x4Nearest = "F32x4Nearest"

	// I8x16Shl shifts 16 i8 lanes left by an i32 count taken modulo the lane width.
	I8x16Shl = "I8x16Shl"

	// I8x16ShrS shifts 16 i8 lanes right arithmetically by an i32 count taken modulo the
	// lane width.
	I8x16ShrS = "I8x16ShrS"

	// I8x16ShrU shifts 16 i8 lanes right logically by an i32 count taken modulo the lane
	// width.
	I8x16ShrU = "I8x16ShrU"

	// I8x16Add adds 16 i8 lanes.
	I8x16Add = "I8x16Add"

	// I8x16AddSatS adds with signed saturation 16 i8 lanes.
	I8x16AddSatS = "I8x16AddSatS"

	// I8x16AddSatU adds with unsigned saturation 16 i8 lanes.
	I8x16AddSatU = "I8x16AddSatU"

	// I8x16Sub subtracts 16 i8 lanes.
	I8x16Sub = "I8x16Sub"

	// I8x16SubSatS subtracts with signed saturation 16 i8 lanes.
	I8x16SubSatS = "I8x16SubSatS"

	// I8x16SubSatU subtracts with unsigned saturation 16 i8 lanes.
	I8x16SubSatU = "I8x16SubSatU"

	// F64x2Ceil rounds up two float64 lanes.
	F64x2Ceil = "F64x2Ceil"

	// F64x2Floor rounds down two float64 lanes.
	F64x2Floor = "F64x2Floor"

	// I8x16MinS takes the signed minimum of 16 i8 lanes.
	I8x16MinS = "I8x16MinS"

	// I8x16MinU takes the unsigned minimum of 16 i8 lanes.
	I8x16MinU = "I8x16MinU"

	// I8x16MaxS takes the signed maximum of 16 i8 lanes.
	I8x16MaxS = "I8x16MaxS"

	// I8x16MaxU takes the unsigned maximum of 16 i8 lanes.
	I8x16MaxU = "I8x16MaxU"

	// F64x2Trunc rounds towards zero two float64 lanes.
	F64x2Trunc = "F64x2Trunc"

	// I8x16AvgrU takes the rounded unsigned average of 16 i8 lanes.
	I8x16AvgrU = "I8x16AvgrU"

	// I16x8ExtaddPairwiseI8x16S adds adjacent pairs of 16 i8 lanes, sign-extended, into
	// eight i16 lanes.
	I16x8ExtaddPairwiseI8x16S = "I16x8ExtaddPairwiseI8x16S"

	// I16x8ExtaddPairwiseI8x16U adds adjacent pairs of 16 i8 lanes, zero-extended, into
	// eight i16 lanes.
	I16x8ExtaddPairwiseI8x16U = "I16x8ExtaddPairwiseI8x16U"

	// I32x4ExtaddPairwiseI16x8S adds adjacent pairs of eight i16 lanes, sign-extended, into
	// four i32 lanes.
	I32x4ExtaddPairwiseI16x8S = "I32x4ExtaddPairwiseI16x8S"

	// I32x4ExtaddPairwiseI16x8U adds adjacent pairs of eight i16 lanes, zero-extended, into
	// four i32 lanes.
	I32x4ExtaddPairwiseI16x8U = "I32x4ExtaddPairwiseI16x8U"

	// I16x8Abs takes the absolute value of eight i16 lanes.
	I16x8Abs = "I16x8Abs"

	// I16x8Neg negates eight i16 lanes.
	I16x8Neg = "I16x8Neg"

	// I16x8Q15MulrSatS multiplies as Q15 fixed point with rounding and saturation eight i16
	// lanes.
	I16x8Q15MulrSatS = "I16x8Q15MulrSatS"

	// I16x8AllTrue gives an i32 that is 1 when all eight i16 lanes are non-zero.
	I16x8AllTrue = "I16x8AllTrue"

	// I16x8Bitmask gathers the top bit of each of the eight i16 lanes into an i32.
	I16x8Bitmask = "I16x8Bitmask"

	// I16x8NarrowI32x4S narrows two vectors of four i32 lanes into eight i16 lanes with
	// signed saturation.
	I16x8NarrowI32x4S = "I16x8NarrowI32x4S"

	// I16x8NarrowI32x4U narrows two vectors of four i32 lanes into eight i16 lanes with
	// unsigned saturation.
	I16x8NarrowI32x4U = "I16x8NarrowI32x4U"

	// I16x8ExtendLowI8x16S sign-extends the low half of 16 i8 lanes into eight i16 lanes.
	I16x8ExtendLowI8x16S = "I16x8ExtendLowI8x16S"

	// I16x8ExtendHighI8x16S sign-extends the high half of 16 i8 lanes into eight i16 lanes.
	I16x8ExtendHighI8x16S = "I16x8ExtendHighI8x16S"

	// I16x8ExtendLowI8x16U zero-extends the low half of 16 i8 lanes into eight i16 lanes.
	I16x8ExtendLowI8x16U = "I16x8ExtendLowI8x16U"

	// I16x8ExtendHighI8x16U zero-extends the high half of 16 i8 lanes into eight i16 lanes.
	I16x8ExtendHighI8x16U = "I16x8ExtendHighI8x16U"

	// I16x8Shl shifts eight i16 lanes left by an i32 count taken modulo the lane width.
	I16x8Shl = "I16x8Shl"

	// I16x8ShrS shifts eight i16 lanes right arithmetically by an i32 count taken modulo the
	// lane width.
	I16x8ShrS = "I16x8ShrS"

	// I16x8ShrU shifts eight i16 lanes right logically by an i32 count taken modulo the lane
	// width.
	I16x8ShrU = "I16x8ShrU"

	// I16x8Add adds eight i16 lanes.
	I16x8Add = "I16x8Add"

	// I16x8AddSatS adds with signed saturation eight i16 lanes.
	I16x8AddSatS = "I16x8AddSatS"

	// I16x8AddSatU adds with unsigned saturation eight i16 lanes.
	I16x8AddSatU = "I16x8AddSatU"

	// I16x8Sub subtracts eight i16 lanes.
	I16x8Sub = "I16x8Sub"

	// I16x8SubSatS subtracts with signed saturation eight i16 lanes.
	I16x8SubSatS = "I16x8SubSatS"

	// I16x8SubSatU subtracts with unsigned saturation eight i16 lanes.
	I16x8SubSatU = "I16x8SubSatU"

	// F64x2Nearest rounds to nearest even two float64 lanes.
	F64x2Nearest = "F64x2Nearest"

	// I16x8Mul multiplies eight i16 lanes.
	I16x8Mul = "I16x8Mul"

	// I16x8MinS takes the signed minimum of eight i16 lanes.
	I16x8MinS = "I16x8MinS"

	// I16x8MinU takes the unsigned minimum of eight i16 lanes.
	I16x8MinU = "I16x8MinU"

	// I16x8MaxS takes the signed maximum of eight i16 lanes.
	I16x8MaxS = "I16x8MaxS"

	// I16x8MaxU takes the unsigned maximum of eight i16 lanes.
	I16x8MaxU = "I16x8MaxU"

	// I16x8AvgrU takes the rounded unsigned average of eight i16 lanes.
	I16x8AvgrU = "I16x8AvgrU"

	// I16x8ExtmulLowI8x16S multiplies the low halves of 16 i8 lanes, sign-extended, into
	// eight i16 lanes.
	I16x8ExtmulLowI8x16S = "I16x8ExtmulLowI8x16S"

	// I16x8ExtmulHighI8x16S multiplies the high halves of 16 i8 lanes, sign-extended, into
	// eight i16 lanes.
	I16x8ExtmulHighI8x16S = "I16x8ExtmulHighI8x16S"

	// I16x8ExtmulLowI8x16U multiplies the low halves of 16 i8 lanes, zero-extended, into
	// eight i16 lanes.
	I16x8ExtmulLowI8x16U = "I16x8ExtmulLowI8x16U"

	// I16x8ExtmulHighI8x16U multiplies the high halves of 16 i8 lanes, zero-extended, into
	// eight i16 lanes.
	I16x8ExtmulHighI8x16U = "I16x8ExtmulHighI8x16U"

	// I32x4Abs takes the absolute value of four i32 lanes.
	I32x4Abs = "I32x4Abs"

	// I32x4Neg negates four i32 lanes.
	I32x4Neg = "I32x4Neg"

	// I32x4AllTrue gives an i32 that is 1 when all four i32 lanes are non-zero.
	I32x4AllTrue = "I32x4AllTrue"

	// I32x4Bitmask gathers the top bit of each of the four i32 lanes into an i32.
	I32x4Bitmask = "I32x4Bitmask"

	// I32x4ExtendLowI16x8S sign-extends the low half of eight i16 lanes into four i32 lanes.
	I32x4ExtendLowI16x8S = "I32x4ExtendLowI16x8S"

	// I32x4ExtendHighI16x8S sign-extends the high half of eight i16 lanes into four i32
	// lanes.
	I32x4ExtendHighI16x8S = "I32x4ExtendHighI16x8S"

	// I32x4ExtendLowI16x8U zero-extends the low half of eight i16 lanes into four i32 lanes.
	I32x4ExtendLowI16x8U = "I32x4ExtendLowI16x8U"

	// I32x4ExtendHighI16x8U zero-extends the high half of eight i16 lanes into four i32
	// lanes.
	I32x4ExtendHighI16x8U = "I32x4ExtendHighI16x8U"

	// I32x4Shl shifts four i32 lanes left by an i32 count taken modulo the lane width.
	I32x4Shl = "I32x4Shl"

	// I32x4ShrS shifts four i32 lanes right arithmetically by an i32 count taken modulo the
	// lane width.
	I32x4ShrS = "I32x4ShrS"

	// I32x4ShrU shifts four i32 lanes right logically by an i32 count taken modulo the lane
	// width.
	I32x4ShrU = "I32x4ShrU"

	// I32x4Sub subtracts four i32 lanes.
	I32x4Sub = "I32x4Sub"

	// I32x4Mul multiplies four i32 lanes.
	I32x4Mul = "I32x4Mul"

	// I32x4MinS takes the signed minimum of four i32 lanes.
	I32x4MinS = "I32x4MinS"

	// I32x4MinU takes the unsigned minimum of four i32 lanes.
	I32x4MinU = "I32x4MinU"

	// I32x4MaxS takes the signed maximum of four i32 lanes.
	I32x4MaxS = "I32x4MaxS"

	// I32x4MaxU takes the unsigned maximum of four i32 lanes.
	I32x4MaxU = "I32x4MaxU"

	// I32x4DotI16x8S multiplies signed i16 lanes and adds adjacent products into four i32
	// lanes.
	I32x4DotI16x8S = "I32x4DotI16x8S"

	// I32x4ExtmulLowI16x8S multiplies the low halves of eight i16 lanes, sign-extended, into
	// four i32 lanes.
	I32x4ExtmulLowI16x8S = "I32x4ExtmulLowI16x8S"

	// I32x4ExtmulHighI16x8S multiplies the high halves of eight i16 lanes, sign-extended,
	// into four i32 lanes.
	I32x4ExtmulHighI16x8S = "I32x4ExtmulHighI16x8S"

	// I32x4ExtmulLowI16x8U multiplies the low halves of eight i16 lanes, zero-extended, into
	// four i32 lanes.
	I32x4ExtmulLowI16x8U = "I32x4ExtmulLowI16x8U"

	// I32x4ExtmulHighI16x8U multiplies the high halves of eight i16 lanes, zero-extended,
	// into four i32 lanes.
	I32x4ExtmulHighI16x8U = "I32x4ExtmulHighI16x8U"

	// I64x2Abs takes the absolute value of two i64 lanes.
	I64x2Abs = "I64x2Abs"

	// I64x2Neg negates two i64 lanes.
	I64x2Neg = "I64x2Neg"

	// I64x2AllTrue gives an i32 that is 1 when all two i64 lanes are non-zero.
	I64x2AllTrue = "I64x2AllTrue"

	// I64x2Bitmask gathers the top bit of each of the two i64 lanes into an i32.
	I64x2Bitmask = "I64x2Bitmask"

	// I64x2ExtendLowI32x4S sign-extends the low half of four i32 lanes into two i64 lanes.
	I64x2ExtendLowI32x4S = "I64x2ExtendLowI32x4S"

	// I64x2ExtendHighI32x4S sign-extends the high half of four i32 lanes into two i64 lanes.
	I64x2ExtendHighI32x4S = "I64x2ExtendHighI32x4S"

	// I64x2ExtendLowI32x4U zero-extends the low half of four i32 lanes into two i64 lanes.
	I64x2ExtendLowI32x4U = "I64x2ExtendLowI32x4U"

	// I64x2ExtendHighI32x4U zero-extends the high half of four i32 lanes into two i64 lanes.
	I64x2ExtendHighI32x4U = "I64x2ExtendHighI32x4U"

	// I64x2Shl shifts two i64 lanes left by an i32 count taken modulo the lane width.
	I64x2Shl = "I64x2Shl"

	// I64x2ShrS shifts two i64 lanes right arithmetically by an i32 count taken modulo the
	// lane width.
	I64x2ShrS = "I64x2ShrS"

	// I64x2ShrU shifts two i64 lanes right logically by an i32 count taken modulo the lane
	// width.
	I64x2ShrU = "I64x2ShrU"

	// I64x2Sub subtracts two i64 lanes.
	I64x2Sub = "I64x2Sub"

	// I64x2Mul multiplies two i64 lanes.
	I64x2Mul = "I64x2Mul"

	// I64x2Eq compares two i64 lanes for equality, giving all-ones or zero lanes.
	I64x2Eq = "I64x2Eq"

	// I64x2Ne compares two i64 lanes for inequality, giving all-ones or zero lanes.
	I64x2Ne = "I64x2Ne"

	// I64x2LtS compares two i64 lanes signed less-than, giving all-ones or zero lanes.
	I64x2LtS = "I64x2LtS"

	// I64x2GtS compares two i64 lanes signed greater-than, giving all-ones or zero lanes.
	I64x2GtS = "I64x2GtS"

	// I64x2LeS compares two i64 lanes signed less-or-equal, giving all-ones or zero lanes.
	I64x2LeS = "I64x2LeS"

	// I64x2GeS compares two i64 lanes signed greater-or-equal, giving all-ones or zero
	// lanes.
	I64x2GeS = "I64x2GeS"

	// I64x2ExtmulLowI32x4S multiplies the low halves of four i32 lanes, sign-extended, into
	// two i64 lanes.
	I64x2ExtmulLowI32x4S = "I64x2ExtmulLowI32x4S"

	// I64x2ExtmulHighI32x4S multiplies the high halves of four i32 lanes, sign-extended,
	// into two i64 lanes.
	I64x2ExtmulHighI32x4S = "I64x2ExtmulHighI32x4S"

	// I64x2ExtmulLowI32x4U multiplies the low halves of four i32 lanes, zero-extended, into
	// two i64 lanes.
	I64x2ExtmulLowI32x4U = "I64x2ExtmulLowI32x4U"

	// I64x2ExtmulHighI32x4U multiplies the high halves of four i32 lanes, zero-extended,
	// into two i64 lanes.
	I64x2ExtmulHighI32x4U = "I64x2ExtmulHighI32x4U"

	// F32x4Abs takes the absolute value of four float32 lanes.
	F32x4Abs = "F32x4Abs"

	// F32x4Neg negates four float32 lanes.
	F32x4Neg = "F32x4Neg"

	// F32x4Sqrt takes the square root of four float32 lanes.
	F32x4Sqrt = "F32x4Sqrt"

	// F32x4Div divides four float32 lanes.
	F32x4Div = "F32x4Div"

	// F32x4Min takes the minimum (NaN-propagating, -0 below +0) of four float32 lanes.
	//
	// amd64 MINPS instead returns the second operand when either is NaN. F32x4Pmin is the
	// select-on-compare form that maps onto it with the operands swapped.
	F32x4Min = "F32x4Min"

	// F32x4Max takes the maximum (NaN-propagating, +0 above -0) of four float32 lanes.
	//
	// amd64 MAXPS instead returns the second operand when either is NaN. F32x4Pmax is the
	// select-on-compare form that maps onto it with the operands swapped.
	F32x4Max = "F32x4Max"

	// F32x4Pmin selects b when b < a, or a otherwise, in each float32 lane.
	F32x4Pmin = "F32x4Pmin"

	// F32x4Pmax selects b when a < b, or a otherwise, in each float32 lane.
	F32x4Pmax = "F32x4Pmax"

	// F64x2Abs takes the absolute value of two float64 lanes.
	F64x2Abs = "F64x2Abs"

	// F64x2Neg negates two float64 lanes.
	F64x2Neg = "F64x2Neg"

	// F64x2Sqrt takes the square root of two float64 lanes.
	F64x2Sqrt = "F64x2Sqrt"

	// F64x2Min takes the minimum (NaN-propagating, -0 below +0) of two float64 lanes.
	//
	// amd64 MINPD instead returns the second operand when either is NaN. F64x2Pmin is the
	// select-on-compare form that maps onto it with the operands swapped.
	F64x2Min = "F64x2Min"

	// F64x2Max takes the maximum (NaN-propagating, +0 above -0) of two float64 lanes.
	//
	// amd64 MAXPD instead returns the second operand when either is NaN. F64x2Pmax is the
	// select-on-compare form that maps onto it with the operands swapped.
	F64x2Max = "F64x2Max"

	// F64x2Pmin selects b when b < a, or a otherwise, in each float64 lane.
	F64x2Pmin = "F64x2Pmin"

	// F64x2Pmax selects b when a < b, or a otherwise, in each float64 lane.
	F64x2Pmax = "F64x2Pmax"

	// I32x4TruncSatF32x4S converts four float32 lanes to signed i32, saturating, with NaN
	// giving 0.
	I32x4TruncSatF32x4S = "I32x4TruncSatF32x4S"

	// I32x4TruncSatF32x4U converts four float32 lanes to unsigned i32, saturating, with NaN
	// giving 0.
	I32x4TruncSatF32x4U = "I32x4TruncSatF32x4U"

	// F32x4ConvertI32x4S converts four signed i32 lanes to float32.
	F32x4ConvertI32x4S = "F32x4ConvertI32x4S"

	// F32x4ConvertI32x4U converts four unsigned i32 lanes to float32.
	F32x4ConvertI32x4U = "F32x4ConvertI32x4U"

	// I32x4TruncSatF64x2SZero converts two float64 lanes to signed i32 in the low lanes,
	// saturating, zeroing the high two.
	I32x4TruncSatF64x2SZero = "I32x4TruncSatF64x2SZero"

	// I32x4TruncSatF64x2UZero converts two float64 lanes to unsigned i32 in the low lanes,
	// saturating, zeroing the high two.
	I32x4TruncSatF64x2UZero = "I32x4TruncSatF64x2UZero"

	// F64x2ConvertLowI32x4S converts the low two signed i32 lanes to float64.
	F64x2ConvertLowI32x4S = "F64x2ConvertLowI32x4S"

	// F64x2ConvertLowI32x4U converts the low two unsigned i32 lanes to float64.
	F64x2ConvertLowI32x4U = "F64x2ConvertLowI32x4U"
)
