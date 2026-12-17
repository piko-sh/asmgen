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
	"context"
	"errors"
	"fmt"
	"strings"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmppc64"
)

const (
	// mnemonicColumnWidth is the standard column width for ppc64 Plan 9 assembly mnemonic
	// alignment.
	mnemonicColumnWidth = 8

	// counterRegister names the PowerPC count register used for indirect branches.
	counterRegister = "CTR"

	// indirectCounterOperand is the indirect branch operand targeting CTR.
	indirectCounterOperand = "(CTR)"

	// functionEntryRegister is R12, which the ELFv2 ABI requires to hold a function's
	// address at its global entry point so position-independent code can derive its TOC.
	functionEntryRegister = "R12"

	// branchPrefix prefixes Condition values to form branch mnemonics such as BEQ.
	branchPrefix = "B"

	// zeroImmediate is the Plan 9 zero literal operand.
	zeroImmediate = "$0"

	// pointerShiftImmediate shifts a table index left by 3 to scale by 8 bytes.
	pointerShiftImmediate = "$3"
)

var (
	_ asmgen.ArchitecturePort = (*PPC64Arch)(nil)

	_ asmgen.HandlerValidator = (*PPC64Arch)(nil)
)

// Option configures a PPC64Arch adapter.
type Option func(*PPC64Arch)

// PPC64Arch implements ArchitecturePort and HandlerValidator for 64-bit PowerPC Plan 9
// assembly generation.
type PPC64Arch struct {
	// optionErr collects configuration errors for Err and ValidateHandler.
	optionErr error

	// architecture identifies whether this adapter emits ppc64le, ppc64 or ppc64x files.
	architecture asmgen.Architecture

	// isaLevel is the minimum Power ISA level configured for helpers and validation.
	isaLevel ISALevel
}

// NewLittleEndian creates a new little-endian ppc64le architecture adapter.
//
// Takes options (...Option) which optionally configure the Power ISA level.
//
// Returns *PPC64Arch which targets ArchitecturePPC64LE.
func NewLittleEndian(options ...Option) *PPC64Arch {
	return newPPC64Arch(asmgen.ArchitecturePPC64LE, options)
}

// NewBigEndian creates a new big-endian ppc64 architecture adapter.
//
// Takes options (...Option) which optionally configure the Power ISA level.
//
// Returns *PPC64Arch which targets ArchitecturePPC64.
func NewBigEndian(options ...Option) *PPC64Arch {
	return newPPC64Arch(asmgen.ArchitecturePPC64, options)
}

// NewShared targets both ppc64 and ppc64le with one ppc64x file. Endian-sensitive helpers
// fail when called on a shared adapter.
//
// Takes options (...Option) which optionally configure the Power ISA level.
//
// Returns *PPC64Arch which targets ArchitecturePPC64X.
func NewShared(options ...Option) *PPC64Arch {
	return newPPC64Arch(asmgen.ArchitecturePPC64X, options)
}

// Arch returns the target architecture identifier configured on this adapter.
//
// Returns asmgen.Architecture which is ArchitecturePPC64LE, ArchitecturePPC64 or
// ArchitecturePPC64X.
func (a *PPC64Arch) Arch() asmgen.Architecture {
	return a.architecture
}

// ByteOrder returns the native byte order of the configured ppc64 target.
//
// Returns asmgen.ByteOrder which is LittleEndian for NewLittleEndian, BigEndian for
// NewBigEndian and ByteOrderUnknown for NewShared.
func (a *PPC64Arch) ByteOrder() asmgen.ByteOrder {
	return a.architecture.ByteOrder()
}

// ISA returns the configured Power ISA level.
//
// Returns ISALevel which defaults to ISAPower8.
func (a *PPC64Arch) ISA() ISALevel {
	return a.isaLevel
}

// Err returns any configuration error recorded while constructing this adapter.
//
// Returns error which wraps asmgen.ErrInvalidOption when an invalid option was supplied.
func (a *PPC64Arch) Err() error {
	return a.optionErr
}

// BuildConstraint restricts the generated file to the selected PowerPC targets.
//
// POWER8 uses architecture names. Higher levels use GOPPC64 feature tags to exclude older
// CPUs.
//
// Returns string which starts with " && " and joins shared targets with a parenthesised
// OR.
func (a *PPC64Arch) BuildConstraint() string {
	if a.isaLevel == ISAPower8 {
		switch a.architecture {
		case asmgen.ArchitecturePPC64:
			return " && ppc64"
		case asmgen.ArchitecturePPC64X:
			return " && (ppc64 || ppc64le)"
		default:
			return " && ppc64le"
		}
	}
	feature := "." + a.isaLevel.String()
	switch a.architecture {
	case asmgen.ArchitecturePPC64:
		return " && ppc64" + feature
	case asmgen.ArchitecturePPC64X:
		return " && (ppc64" + feature + " || ppc64le" + feature + ")"
	default:
		return " && ppc64le" + feature
	}
}

// ValidateHandler checks register use, instruction forms and the configured Power ISA
// level.
//
// Takes body (string) which is the emitted handler body without its TEXT directive.
//
// Returns error which joins any configuration error with the validation result. Body
// problems wrap asmgen.ErrHandlerValidation. Cancellation wraps asmgen.ErrCancelled and
// the context's cause.
func (a *PPC64Arch) ValidateHandler(ctx context.Context, _ string, body string) error {
	return errors.Join(a.optionErr, validateBody(ctx, body, a.architecture, a.isaLevel))
}

// MoveRegister emits a MOVD instruction copying source to destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source register or operand.
// Takes destination (string) which is the destination register.
func (*PPC64Arch) MoveRegister(e *asmgen.Emitter, source string, destination string) {
	if !e.RequireOperands("ppc64 MoveRegister", source, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationMove64Bits, source+asmgen.OperandSeparator+destination)
}

// LoadImmediate emits a MOVD instruction loading an immediate value into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes value (string) which is the Plan 9 immediate literal.
// Takes destination (string) which is the destination register.
func (*PPC64Arch) LoadImmediate(e *asmgen.Emitter, value string, destination string) {
	if !e.RequireOperands("ppc64 LoadImmediate", value, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationMove64Bits, value+asmgen.OperandSeparator+destination)
}

// Return emits a RET instruction.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
func (*PPC64Arch) Return(e *asmgen.Emitter) {
	e.Instruction(asmppc64.OperationReturn)
}

// BranchOnCondition emits a conditional branch (B<condition>) to label.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes condition (string) which is the branch condition suffix, such as "EQ".
// Takes label (string) which is the target label.
func (a *PPC64Arch) BranchOnCondition(e *asmgen.Emitter, condition string, label string) {
	a.BranchIf(e, Condition(condition), label)
}

// BranchIf emits a conditional branch (B<condition>) to label using CR0.
//
// An unknown condition records a failure on e and emits nothing.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes condition (Condition) which is the branch condition.
// Takes label (string) which is the target label.
func (*PPC64Arch) BranchIf(e *asmgen.Emitter, condition Condition, label string) {
	if !condition.Valid() {
		e.Fail("unknown ppc64 branch condition %q", string(condition))
		return
	}
	if !e.RequireOperands("ppc64 BranchIf", label) {
		return
	}
	e.Columned(mnemonicColumnWidth, branchPrefix+string(condition), label)
}

// BranchIfConditionRegister emits a conditional branch testing an explicit condition
// register field such as CR1 or CR6.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes condition (Condition) which is the branch condition.
// Takes conditionRegisterField (string) which is the condition register field, such as
// "CR6".
// Takes label (string) which is the target label.
func (*PPC64Arch) BranchIfConditionRegister(
	e *asmgen.Emitter,
	condition Condition,
	conditionRegisterField string,
	label string,
) {
	if !condition.Valid() {
		e.Fail("unknown ppc64 branch condition %q", string(condition))
		return
	}
	if !isConditionRegisterField(conditionRegisterField) {
		e.Fail("invalid ppc64 condition register field %q", conditionRegisterField)
		return
	}
	if !e.RequireOperands("ppc64 BranchIfConditionRegister", label) {
		return
	}
	e.Columned(mnemonicColumnWidth, branchPrefix+string(condition), conditionRegisterField+asmgen.OperandSeparator+label)
}

// UnconditionalBranch emits a BR instruction to label.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes label (string) which is the target label.
func (*PPC64Arch) UnconditionalBranch(e *asmgen.Emitter, label string) {
	if !e.RequireOperands("ppc64 UnconditionalBranch", label) {
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationBranch, label)
}

// TestAndBranch compares register against zero and branches when condition holds.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes register (string) which is the register to test.
// Takes condition (string) which is "ZERO" or "NONZERO".
// Takes label (string) which is the target label.
func (a *PPC64Arch) TestAndBranch(e *asmgen.Emitter, register string, condition string, label string) {
	a.TestAndBranchIf(e, register, asmgen.TestCondition(condition), label)
}

// TestAndBranchIf emits CMP register, $0 followed by BEQ or BNE to label.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes register (string) which is the register to test.
// Takes condition (asmgen.TestCondition) which selects zero or non-zero branching.
// Takes label (string) which is the target label.
func (a *PPC64Arch) TestAndBranchIf(e *asmgen.Emitter, register string, condition asmgen.TestCondition, label string) {
	if !condition.Valid() {
		e.Fail("unknown ppc64 test condition %q", string(condition))
		return
	}
	if !e.RequireOperands("ppc64 TestAndBranchIf", register, label) {
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationCompare64Bits, register+asmgen.OperandSeparator+zeroImmediate)
	if condition == asmgen.TestZero {
		a.BranchIf(e, ConditionEqual, label)
		return
	}
	a.BranchIf(e, ConditionNotEqual, label)
}

// JumpIndirect emits a tail call through R12 and CTR.
//
// Shared libraries, PIE binaries and plugins use R12 to locate the table of contents at
// function entry. The jump overwrites R12 and CTR. Use a frameless ($0) function with the
// caller's return address still in LR.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes targetRegister (string) which holds the target code address (must not be R0).
func (*PPC64Arch) JumpIndirect(e *asmgen.Emitter, targetRegister string) {
	target := strings.TrimSpace(targetRegister)
	if !e.RequireOperands("ppc64 JumpIndirect", target) {
		return
	}
	if target == zeroIndexRegister {
		e.Fail("ppc64 JumpIndirect requires a non-R0 target register, got %q", targetRegister)
		return
	}
	if target != functionEntryRegister {
		e.Columned(mnemonicColumnWidth, asmppc64.OperationMove64Bits, target+asmgen.OperandSeparator+functionEntryRegister)
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationMove64Bits, functionEntryRegister+asmgen.OperandSeparator+counterRegister)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationBranch, indirectCounterOperand)
}

// JumpTable emits a tail call through a table of 64-bit function addresses.
//
// Follow the frame requirements of JumpIndirect. Check the index before jumping because
// the generated code omits bounds checks. Each 8-byte DATA entry must name a TEXT symbol
// using $symbol(SB). The base register must differ from both the index and the target.
// The jump overwrites R12 and CTR.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes tableSymbol (string) which names the table, such as "dispatchTable<>".
// Takes indexRegister (string) which holds the zero-based entry index (must not be R12).
// Takes baseRegister (string) which receives the table base address (must not be R0 or
// R12).
// Takes targetRegister (string) which must be a register other than R0 for the scaled
// offset and target address.
func (a *PPC64Arch) JumpTable(
	e *asmgen.Emitter,
	tableSymbol string,
	indexRegister string,
	baseRegister string,
	targetRegister string,
) {
	symbol := strings.TrimSpace(tableSymbol)
	base := strings.TrimSpace(baseRegister)
	index := strings.TrimSpace(indexRegister)
	target := strings.TrimSpace(targetRegister)
	if !e.RequireOperands("ppc64 JumpTable", symbol, index, base, target) {
		return
	}
	if base == zeroIndexRegister || target == zeroIndexRegister {
		e.Fail("ppc64 JumpTable requires non-R0 base (%q) and target (%q) registers", base, target)
		return
	}
	if base == functionEntryRegister || index == functionEntryRegister {
		e.Fail("ppc64 JumpTable reserves R12 for the jump target; base (%q) and index (%q) must not be R12", base, index)
		return
	}
	if base == index || base == target {
		e.Fail("ppc64 JumpTable requires base %q to differ from index %q and target %q", base, index, target)
		return
	}
	e.Columned(mnemonicColumnWidth, asmppc64.OperationMove64Bits, "$"+symbol+asmgen.SymbolBaseSuffix+asmgen.OperandSeparator+base)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationShiftLeft64Bits,
		pointerShiftImmediate+asmgen.OperandSeparator+index+asmgen.OperandSeparator+target)
	e.Columned(mnemonicColumnWidth, asmppc64.OperationMove64Bits, "("+base+")("+target+")"+asmgen.OperandSeparator+target)
	a.JumpIndirect(e, target)
}

// WithISA configures the minimum Power ISA generation for a PPC64Arch adapter.
//
// Err and ValidateHandler report asmgen.ErrInvalidOption for an unknown level.
//
// Takes level (ISALevel) which is ISAPower8, ISAPower9 or ISAPower10.
//
// Returns Option which applies the ISA level to a PPC64Arch.
func WithISA(level ISALevel) Option {
	return func(architecture *PPC64Arch) {
		if !level.Valid() {
			architecture.optionErr = errors.Join(
				architecture.optionErr,
				fmt.Errorf("%w: unknown ppc64 ISA level %d", asmgen.ErrInvalidOption, level),
			)
			return
		}
		architecture.isaLevel = level
	}
}

// newPPC64Arch constructs a PPC64Arch with defaults and applies options in order.
//
// Takes target (asmgen.Architecture) which selects ppc64le, ppc64 or ppc64x.
// Takes options ([]Option) which configure the adapter.
//
// Returns *PPC64Arch which uses the supplied options.
func newPPC64Arch(target asmgen.Architecture, options []Option) *PPC64Arch {
	adapter := &PPC64Arch{
		optionErr:    nil,
		architecture: target,
		isaLevel:     ISAPower8,
	}
	for index, option := range options {
		if option == nil {
			adapter.optionErr = errors.Join(
				adapter.optionErr,
				fmt.Errorf("%w: ppc64 option %d is nil", asmgen.ErrInvalidOption, index),
			)
			continue
		}
		option(adapter)
	}
	return adapter
}
