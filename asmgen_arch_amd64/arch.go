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

package asmgen_arch_amd64

import (
	"strings"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmamd64"
)

const (
	// mnemonicColumnWidth is the standard column width for amd64 Plan 9 assembly mnemonic
	// alignment.
	mnemonicColumnWidth = 8

	// jumpPrefix prefixes Condition values to form conditional jump mnemonics such as JEQ.
	jumpPrefix = "J"

	// pointerScaleSuffix scales an index register by 8 bytes for 64-bit pointer tables.
	pointerScaleSuffix = "*8)"
)

// AMD64Arch implements ArchitecturePort for x86-64 Plan 9 assembly generation. All
// methods are stateless text mappers.
type AMD64Arch struct{}

var (
	_ asmgen.ArchitecturePort = (*AMD64Arch)(nil)
)

// New creates a new AMD64 architecture adapter.
//
// Returns *AMD64Arch ready for use.
func New() *AMD64Arch {
	return &AMD64Arch{}
}

// Arch returns the architecture identifier for amd64.
//
// Returns asmgen.Architecture which is always ArchitectureAMD64.
func (*AMD64Arch) Arch() asmgen.Architecture { return asmgen.ArchitectureAMD64 }

// ByteOrder returns the native byte order of amd64.
//
// Returns asmgen.ByteOrder which is ArchitectureAMD64's byte order, LittleEndian.
func (*AMD64Arch) ByteOrder() asmgen.ByteOrder { return asmgen.ArchitectureAMD64.ByteOrder() }

// BuildConstraint returns the build constraint suffix for amd64.
//
// Returns string which is " && amd64".
func (*AMD64Arch) BuildConstraint() string { return " && amd64" }

// MoveRegister emits a MOVQ instruction copying source to destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source register or operand.
// Takes destination (string) which is the destination register.
func (*AMD64Arch) MoveRegister(e *asmgen.Emitter, source string, destination string) {
	e.Columned(mnemonicColumnWidth, asmamd64.OperationMove64Bits, source+asmgen.OperandSeparator+destination)
}

// LoadImmediate emits a MOVQ instruction loading an immediate value.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes value (string) which is the immediate value to load.
// Takes destination (string) which is the destination register.
func (*AMD64Arch) LoadImmediate(e *asmgen.Emitter, value string, destination string) {
	e.Columned(mnemonicColumnWidth, asmamd64.OperationMove64Bits, value+asmgen.OperandSeparator+destination)
}

// Return emits a RET instruction. Returns from the current function.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
func (*AMD64Arch) Return(e *asmgen.Emitter) { e.Instruction(asmamd64.OperationReturn) }

// BranchOnCondition emits a conditional branch (J<condition>) to the given label.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes condition (string) which is the branch condition suffix, such as "EQ". An unknown
// condition is recorded with e.Fail and emits nothing.
// Takes label (string) which is the target label.
func (a *AMD64Arch) BranchOnCondition(e *asmgen.Emitter, condition string, label string) {
	a.BranchIf(e, Condition(condition), label)
}

// BranchIf emits a conditional branch (J<condition>) to the given label.
//
// An unknown condition records a failure on e and emits nothing.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes condition (Condition) which is the branch condition.
// Takes label (string) which is the target label, emitted without surrounding whitespace.
func (*AMD64Arch) BranchIf(e *asmgen.Emitter, condition Condition, label string) {
	if !condition.Valid() {
		e.Fail("unknown amd64 branch condition %q", string(condition))
		return
	}
	if !e.RequireOperands("amd64 branch", label) {
		return
	}
	e.Columned(mnemonicColumnWidth, jumpPrefix+string(condition), strings.TrimSpace(label))
}

// UnconditionalBranch emits a JMP instruction to the given label.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes label (string) which is the target label, emitted without surrounding whitespace.
func (*AMD64Arch) UnconditionalBranch(e *asmgen.Emitter, label string) {
	if !e.RequireOperands("amd64 unconditional branch", label) {
		return
	}
	e.Columned(mnemonicColumnWidth, asmamd64.OperationJump, strings.TrimSpace(label))
}

// TestAndBranch emits a TESTQ followed by a conditional branch.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes register (string) which is the register to test.
// Takes condition (string) which is "ZERO" or "NONZERO". An unknown condition is recorded
// with e.Fail and emits nothing.
// Takes label (string) which is the target label.
func (a *AMD64Arch) TestAndBranch(e *asmgen.Emitter, register string, condition string, label string) {
	a.TestAndBranchIf(e, register, asmgen.TestCondition(condition), label)
}

// TestAndBranchIf emits a TESTQ followed by a conditional branch that jumps to label when
// register meets condition.
//
// An unknown condition records a failure on e and emits nothing.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes register (string) which is the register to test, emitted without surrounding
// whitespace.
// Takes condition (asmgen.TestCondition) which selects the zero or non-zero outcome.
// Takes label (string) which is the target label, emitted without surrounding whitespace.
func (*AMD64Arch) TestAndBranchIf(e *asmgen.Emitter, register string, condition asmgen.TestCondition, label string) {
	if !condition.Valid() {
		e.Fail("unknown amd64 test condition %q", string(condition))
		return
	}
	if !e.RequireOperands("amd64 test-and-branch", register, label) {
		return
	}
	register = strings.TrimSpace(register)
	label = strings.TrimSpace(label)
	e.Columned(mnemonicColumnWidth, asmamd64.OperationTest64Bits, register+asmgen.OperandSeparator+register)
	if condition == asmgen.TestZero {
		e.Columned(mnemonicColumnWidth, asmamd64.OperationJumpIfZero, label)
		return
	}
	e.Columned(mnemonicColumnWidth, asmamd64.OperationJumpIfNotZero, label)
}

// JumpIndirect emits a tail call through a register.
//
// The jump skips the epilogue. Use a frameless ($0) function and a target that expects
// the same argument frame and returns directly to the caller.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes targetRegister (string) which holds the target code address, emitted without
// surrounding whitespace.
func (*AMD64Arch) JumpIndirect(e *asmgen.Emitter, targetRegister string) {
	if !e.RequireOperands("amd64 JumpIndirect", targetRegister) {
		return
	}
	e.Columned(mnemonicColumnWidth, asmamd64.OperationJump, strings.TrimSpace(targetRegister))
}

// JumpTable emits a tail call through a table of 64-bit function addresses.
//
// Follow the frame requirements of JumpIndirect. Check the index before jumping because
// the generated code omits bounds checks. Each 8-byte DATA entry must name a TEXT symbol
// using $symbol(SB).
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes tableSymbol (string) which names the table, such as "dispatchTable<>".
// Takes indexRegister (string) which holds the zero-based entry index.
// Takes baseRegister (string) which receives the table base address and must differ from
// indexRegister.
// Takes targetRegister (string) which receives the loaded code pointer.
func (a *AMD64Arch) JumpTable(
	e *asmgen.Emitter,
	tableSymbol string,
	indexRegister string,
	baseRegister string,
	targetRegister string,
) {
	if !e.RequireOperands("amd64 JumpTable", tableSymbol, indexRegister, baseRegister, targetRegister) {
		return
	}
	symbol := strings.TrimSpace(tableSymbol)
	index := strings.TrimSpace(indexRegister)
	base := strings.TrimSpace(baseRegister)
	target := strings.TrimSpace(targetRegister)
	if base == index {
		e.Fail("amd64 JumpTable requires base %q to differ from index %q", base, index)
		return
	}
	e.Columned(mnemonicColumnWidth, asmamd64.OperationLoadEffectiveAddress64Bits, symbol+asmgen.SymbolBaseSuffix+asmgen.OperandSeparator+base)
	e.Columned(mnemonicColumnWidth, asmamd64.OperationMove64Bits, "("+base+")("+index+pointerScaleSuffix+asmgen.OperandSeparator+target)
	a.JumpIndirect(e, target)
}
