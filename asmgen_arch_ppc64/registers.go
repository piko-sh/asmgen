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
	"errors"
	"fmt"
	"strings"

	"piko.sh/asmast/asmast_arch_ppc64"
	"piko.sh/asmgen/internal/bodyast"
	"piko.sh/safeconv"
)

const (
	// registerBankSize is the number of registers in the R, F and V banks (0 through 31).
	registerBankSize = 32

	// vectorScalarBankSize is the number of VSX registers (VS0 through VS63).
	vectorScalarBankSize = 64

	// conditionRegisterFieldCount is the number of condition register fields (CR0 through
	// CR7).
	conditionRegisterFieldCount = 8

	// vmxVectorScalarBase is the starting VSX index for V0 through V31 (VS32 through VS63).
	vmxVectorScalarBase = 32
)

var (
	// ErrInvalidRegister is returned when an operand does not name a register the requested
	// encoding accepts.
	ErrInvalidRegister = errors.New("asmgen_arch_ppc64: invalid register")

	// ErrInvalidExtendedOpcode is returned when an extended opcode does not fit its
	// instruction form.
	ErrInvalidExtendedOpcode = errors.New("asmgen_arch_ppc64: invalid extended opcode")

	// ppc64Tables holds the Go assembler's ppc64 register tables from asmast.
	ppc64Tables = asmast_arch_ppc64.NewPPC64LE().Rules().Tables
)

// isGeneralRegister reports whether name names a PowerPC general-purpose register R0
// through R31.
//
// Takes name (string) which is the candidate register name.
//
// Returns bool which is true for R0 through R31.
func isGeneralRegister(name string) bool {
	_, ok := bodyast.RegisterInBank(ppc64Tables, name, "R", "R0", registerBankSize)
	return ok
}

// isFloatingPointRegister reports whether name names a scalar floating-point register F0
// through F31.
//
// Takes name (string) which is the candidate register name.
//
// Returns bool which is true for F0 through F31.
func isFloatingPointRegister(name string) bool {
	_, ok := bodyast.RegisterInBank(ppc64Tables, name, "F", "F0", registerBankSize)
	return ok
}

// isVMXRegister reports whether name names a VMX register V0 through V31.
//
// Takes name (string) which is the candidate register name.
//
// Returns bool which is true for V0 through V31.
func isVMXRegister(name string) bool {
	_, ok := bodyast.RegisterInBank(ppc64Tables, name, "V", "V0", registerBankSize)
	return ok
}

// isVSXRegister reports whether name names a VSX register VS0 through VS63.
//
// Takes name (string) which is the candidate register name.
//
// Returns bool which is true for VS0 through VS63.
func isVSXRegister(name string) bool {
	_, ok := bodyast.RegisterInBank(ppc64Tables, name, "VS", "VS0", vectorScalarBankSize)
	return ok
}

// isConditionRegisterField reports whether name names a condition register field CR0
// through CR7.
//
// Takes name (string) which is the candidate condition register field name.
//
// Returns bool which is true for CR0 through CR7.
func isConditionRegisterField(name string) bool {
	_, ok := bodyast.RegisterInBank(ppc64Tables, name, "CR", "CR0", conditionRegisterFieldCount)
	return ok
}

// parseVectorScalarRegister converts a Plan 9 VSX, VMX or floating-point register name
// (VS0-VS63, V0-V31 or F0-F31) into its architectural 6-bit VSX index.
//
// Takes register (string) which is the Plan 9 register name.
//
// Returns uint32 which is the VSX register index in [0, 63].
// Returns error which wraps ErrInvalidRegister when register does not name a VSX, VMX or
// floating-point register.
func parseVectorScalarRegister(register string) (uint32, error) {
	trimmed := strings.TrimSpace(register)
	if number, ok := bodyast.RegisterInBank(ppc64Tables, trimmed, "VS", "VS0", vectorScalarBankSize); ok {
		return safeconv.IntToUint32(number), nil
	}
	if number, ok := bodyast.RegisterInBank(ppc64Tables, trimmed, "V", "V0", registerBankSize); ok {
		return safeconv.IntToUint32(number) + vmxVectorScalarBase, nil
	}
	if number, ok := bodyast.RegisterInBank(ppc64Tables, trimmed, "F", "F0", registerBankSize); ok {
		return safeconv.IntToUint32(number), nil
	}
	return 0, fmt.Errorf("%w: expected VS0-VS63, V0-V31 or F0-F31, got %q", ErrInvalidRegister, register)
}

// sameVectorScalarRegister reports whether two vector register spellings refer to the
// same architectural VSX register (for example V0 and VS32, or identical strings).
//
// Takes first (string) which is the first register name.
// Takes second (string) which is the second register name.
//
// Returns bool which is true when both name the same VSX register.
func sameVectorScalarRegister(first string, second string) bool {
	firstTrimmed := strings.TrimSpace(first)
	secondTrimmed := strings.TrimSpace(second)
	if firstTrimmed == secondTrimmed {
		return true
	}
	firstIndex, firstErr := parseVectorScalarRegister(firstTrimmed)
	secondIndex, secondErr := parseVectorScalarRegister(secondTrimmed)
	return firstErr == nil && secondErr == nil && firstIndex == secondIndex
}
