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
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asms390x"
)

const (
	// mnemonicColumnWidth is the standard column width for s390x Plan 9 assembly mnemonic
	// alignment.
	mnemonicColumnWidth = 8

	// branchPrefix prefixes Condition spellings to form branch mnemonics such as BEQ.
	branchPrefix = "B"

	// orderedBranchMask is the z/Architecture BRC mask for CC in {0, 1, 2} (ordered / no
	// overflow), replacing BVC, which Go encodes with a zero mask.
	orderedBranchMask = 14

	// minBranchMask is the smallest useful 4-bit BRC mask.
	minBranchMask = 1

	// maxBranchMask is the largest 4-bit BRC mask.
	maxBranchMask = 15

	// registerZero names R0, which s390x hardware treats as literal 0 in address
	// calculations and indirect branches.
	registerZero = "R0"

	// zeroImmediate is the Plan 9 zero literal operand.
	zeroImmediate = "$0"

	// pointerShiftImmediate shifts a table index left by 3 to scale by 8 bytes.
	pointerShiftImmediate = "$3"
)

var (
	_ asmgen.ArchitecturePort = (*S390XArch)(nil)

	_ asmgen.HandlerValidator = (*S390XArch)(nil)
)

// FeatureLevel selects the minimum IBM Z Vector Facility generation assumed by helpers
// and static validation.
type FeatureLevel uint8

const (
	// FeatureZ13VX targets z13 Vector Facility (VX), Go's runtime baseline since Go 1.19.
	FeatureZ13VX FeatureLevel = iota

	// FeatureZ14VXE targets z14 Vector-Enhancements Facility 1 (VXE), adding 4x float32
	// vector arithmetic and VFMAX/VFMIN.
	FeatureZ14VXE

	// FeatureZ15VXE2 targets z15 Vector-Enhancements Facility 2 (VXE2), adding VLBR*/VSTBR*
	// byte-reversed vector loads and stores.
	FeatureZ15VXE2
)

// Option configures an S390XArch adapter.
type Option func(*S390XArch)

// S390XArch implements ArchitecturePort and HandlerValidator for IBM Z (s390x) Plan 9
// assembly generation.
type S390XArch struct {
	// optionErr collects configuration errors for Err and ValidateHandler.
	optionErr error

	// featureLevel is the minimum IBM Z Vector Facility generation.
	featureLevel FeatureLevel
}

// Valid reports whether the feature level is a recognised IBM Z generation.
//
// Returns bool which is true for FeatureZ13VX, FeatureZ14VXE or FeatureZ15VXE2.
func (f FeatureLevel) Valid() bool {
	return f == FeatureZ13VX || f == FeatureZ14VXE || f == FeatureZ15VXE2
}

// String returns a human-readable name for the feature level.
//
// Returns string which is "z13-vx", "z14-vxe", "z15-vxe2" or "unknown".
func (f FeatureLevel) String() string {
	switch f {
	case FeatureZ13VX:
		return "z13-vx"
	case FeatureZ14VXE:
		return "z14-vxe"
	case FeatureZ15VXE2:
		return "z15-vxe2"
	default:
		return "unknown"
	}
}

// New creates a new s390x architecture adapter with the default FeatureZ13VX floor.
//
// Takes options (...Option) which optionally configure the feature level.
//
// Returns *S390XArch which uses the supplied options.
func New(options ...Option) *S390XArch {
	adapter := &S390XArch{optionErr: nil, featureLevel: FeatureZ13VX}
	for index, option := range options {
		if option == nil {
			adapter.optionErr = errors.Join(
				adapter.optionErr,
				fmt.Errorf("%w: s390x option %d is nil", asmgen.ErrInvalidOption, index),
			)
			continue
		}
		option(adapter)
	}
	return adapter
}

// Arch returns the architecture identifier for s390x.
//
// Returns asmgen.Architecture which is always ArchitectureS390X.
func (*S390XArch) Arch() asmgen.Architecture {
	return asmgen.ArchitectureS390X
}

// ByteOrder returns the native byte order of s390x.
//
// Returns asmgen.ByteOrder which is always BigEndian.
func (*S390XArch) ByteOrder() asmgen.ByteOrder {
	return asmgen.BigEndian
}

// FeatureLevel returns the minimum IBM Z feature level configured on this adapter.
//
// Returns FeatureLevel which defaults to FeatureZ13VX.
func (a *S390XArch) FeatureLevel() FeatureLevel {
	return a.featureLevel
}

// Err returns any configuration error recorded while constructing this adapter.
//
// Returns error which wraps asmgen.ErrInvalidOption when an invalid option was supplied.
func (a *S390XArch) Err() error {
	return a.optionErr
}

// BuildConstraint returns the build constraint suffix for s390x.
//
// Returns string which is " && s390x".
func (*S390XArch) BuildConstraint() string {
	return " && s390x"
}

// ValidateHandler checks register use, instruction forms and the configured IBM Z feature
// level.
//
// The checks include reads through floating-point registers that alias overwritten vector
// registers.
//
// Takes body (string) which is the emitted handler body without its TEXT directive.
//
// Returns error which joins any configuration error with the validation result. Body
// problems wrap asmgen.ErrHandlerValidation. Cancellation wraps asmgen.ErrCancelled and
// the context's cause.
func (a *S390XArch) ValidateHandler(ctx context.Context, _ string, body string) error {
	return errors.Join(a.optionErr, validateBody(ctx, body, a.featureLevel))
}

// MoveRegister emits a MOVD instruction copying source to destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes source (string) which is the source register or operand.
// Takes destination (string) which is the destination register.
func (*S390XArch) MoveRegister(e *asmgen.Emitter, source string, destination string) {
	if !e.RequireOperands("MoveRegister", source, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, source+asmgen.OperandSeparator+destination)
}

// LoadImmediate emits a MOVD instruction loading an immediate value into destination.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes value (string) which is the Plan 9 immediate literal.
// Takes destination (string) which is the destination register.
func (*S390XArch) LoadImmediate(e *asmgen.Emitter, value string, destination string) {
	if !e.RequireOperands("LoadImmediate", value, destination) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, value+asmgen.OperandSeparator+destination)
}

// Return emits a RET instruction.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
func (*S390XArch) Return(e *asmgen.Emitter) {
	e.Instruction(asms390x.OperationReturn)
}

// BranchOnCondition emits a conditional branch for the named condition to label.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes condition (string) which is a Condition spelling such as "EQ" or "ORDERED".
// Takes label (string) which is the target label.
func (a *S390XArch) BranchOnCondition(e *asmgen.Emitter, condition string, label string) {
	a.BranchIf(e, Condition(condition), label)
}

// BranchIf emits a conditional branch to label. ConditionOrdered uses BRC $14 because Go
// encodes BVC with a zero mask.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes condition (Condition) which selects the branch outcome.
// Takes label (string) which is the target label.
func (a *S390XArch) BranchIf(e *asmgen.Emitter, condition Condition, label string) {
	if !condition.Valid() {
		e.Fail("unknown s390x branch condition %q", string(condition))
		return
	}
	if !e.RequireOperands("s390x branch", label) {
		return
	}
	if condition == ConditionOrdered {
		a.BranchMask(e, orderedBranchMask, label)
		return
	}
	e.Columned(mnemonicColumnWidth, branchPrefix+string(condition), label)
}

// BranchMask emits a BRC instruction with an explicit 4-bit condition-code mask in [1,
// 15].
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes mask (int) which is the 4-bit z/Architecture CC mask (1..15).
// Takes label (string) which is the target label.
func (*S390XArch) BranchMask(e *asmgen.Emitter, mask int, label string) {
	if mask < minBranchMask || mask > maxBranchMask {
		e.Fail("s390x BRC mask %d out of range [%d, %d]", mask, minBranchMask, maxBranchMask)
		return
	}
	if !e.RequireOperands("s390x BRC", label) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationBranchRelativeOnCondition,
		"$"+strconv.Itoa(mask)+asmgen.OperandSeparator+label)
}

// UnconditionalBranch emits a BR instruction to label.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes label (string) which is the target label.
func (*S390XArch) UnconditionalBranch(e *asmgen.Emitter, label string) {
	if !e.RequireOperands("s390x unconditional branch", label) {
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationBranch, label)
}

// TestAndBranch compares register against zero and branches when condition holds.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes register (string) which is the register to test.
// Takes condition (string) which is "ZERO" or "NONZERO".
// Takes label (string) which is the target label.
func (a *S390XArch) TestAndBranch(e *asmgen.Emitter, register string, condition string, label string) {
	a.TestAndBranchIf(e, register, asmgen.TestCondition(condition), label)
}

// TestAndBranchIf emits a fused CMPBEQ or CMPBNE instruction testing register against $0.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes register (string) which is the register to test.
// Takes condition (asmgen.TestCondition) which selects zero or non-zero branching.
// Takes label (string) which is the target label.
func (*S390XArch) TestAndBranchIf(e *asmgen.Emitter, register string, condition asmgen.TestCondition, label string) {
	if !condition.Valid() {
		e.Fail("unknown s390x test condition %q", string(condition))
		return
	}
	if !e.RequireOperands("s390x test-and-branch", register, label) {
		return
	}
	mnemonic := asms390x.OperationCompareBranchNotEqual
	if condition == asmgen.TestZero {
		mnemonic = asms390x.OperationCompareBranchEqual
	}
	e.Columned(mnemonicColumnWidth, mnemonic, register+asmgen.OperandSeparator+zeroImmediate+asmgen.OperandSeparator+label)
}

// JumpIndirect emits a tail call through a register.
//
// R0 is invalid because BR (R0) does nothing. Use a frameless ($0) handler whose target
// returns directly to the original caller.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes targetRegister (string) which holds the target code address (must not be R0).
func (*S390XArch) JumpIndirect(e *asmgen.Emitter, targetRegister string) {
	target := strings.TrimSpace(targetRegister)
	if !e.RequireOperands("JumpIndirect", target) {
		return
	}
	if target == registerZero {
		e.Fail("JumpIndirect requires a non-R0 register on s390x (hardware executes BR (R0) as a no-op)")
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationBranch, "("+target+")")
}

// JumpTable emits a tail call through a table of 64-bit function addresses.
//
// Follow the frame requirements of JumpIndirect. Check the index before jumping because
// the generated code omits bounds checks. Each 8-byte DATA entry must name a TEXT symbol
// using $symbol(SB). The base register must differ from both the index and the target.
//
// Takes e (*asmgen.Emitter) which is the output buffer.
// Takes tableSymbol (string) which names the table, such as "dispatchTable<>".
// Takes indexRegister (string) which holds the zero-based entry index.
// Takes baseRegister (string) which receives the table base address (must not be R0).
// Takes targetRegister (string) which must be a register other than R0 for the scaled
// offset and target address.
func (a *S390XArch) JumpTable(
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
	if !e.RequireOperands("JumpTable", symbol, index, base, target) {
		return
	}
	if base == registerZero || target == registerZero {
		e.Fail("JumpTable cannot use R0 base (%q) or target (%q) on s390x", baseRegister, targetRegister)
		return
	}
	if base == index || base == target {
		e.Fail("JumpTable requires base %q to differ from index %q and target %q", baseRegister, indexRegister, targetRegister)
		return
	}
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, "$"+symbol+asmgen.SymbolBaseSuffix+asmgen.OperandSeparator+base)
	e.Columned(mnemonicColumnWidth, asms390x.OperationShiftLeft64Bits, pointerShiftImmediate+asmgen.OperandSeparator+index+asmgen.OperandSeparator+target)
	e.Columned(mnemonicColumnWidth, asms390x.OperationMove64Bits, "0("+base+")("+target+"*1)"+asmgen.OperandSeparator+target)
	a.JumpIndirect(e, target)
}

// WithFeatureLevel configures the minimum IBM Z Vector Facility generation on an
// S390XArch adapter.
//
// Err and ValidateHandler report asmgen.ErrInvalidOption for an unknown level.
//
// Takes level (FeatureLevel) which is FeatureZ13VX, FeatureZ14VXE or FeatureZ15VXE2.
//
// Returns Option which applies the feature level to an S390XArch.
func WithFeatureLevel(level FeatureLevel) Option {
	return func(architecture *S390XArch) {
		if !level.Valid() {
			architecture.optionErr = errors.Join(
				architecture.optionErr,
				fmt.Errorf("%w: unknown s390x feature level %d", asmgen.ErrInvalidOption, level),
			)
			return
		}
		architecture.featureLevel = level
	}
}
