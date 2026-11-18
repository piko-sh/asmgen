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

package asmgen_arch_arm64

// Condition is the suffix of a Go arm64 conditional branch, such as "EQ" in BEQ.
type Condition string

const (
	// ConditionEqual branches when Z is set (BEQ).
	ConditionEqual Condition = "EQ"

	// ConditionNotEqual branches when Z is clear (BNE).
	ConditionNotEqual Condition = "NE"

	// ConditionLess branches on signed less than (BLT).
	ConditionLess Condition = "LT"

	// ConditionLessOrEqual branches on signed less than or equal (BLE).
	ConditionLessOrEqual Condition = "LE"

	// ConditionGreater branches on signed greater than (BGT).
	ConditionGreater Condition = "GT"

	// ConditionGreaterOrEqual branches on signed greater than or equal (BGE).
	ConditionGreaterOrEqual Condition = "GE"

	// ConditionUnsignedLess branches on unsigned lower, carry clear (BLO, also BCC).
	ConditionUnsignedLess Condition = "LO"

	// ConditionUnsignedLessOrEqual branches on unsigned lower or same (BLS).
	ConditionUnsignedLessOrEqual Condition = "LS"

	// ConditionUnsignedGreater branches on unsigned higher (BHI).
	ConditionUnsignedGreater Condition = "HI"

	// ConditionUnsignedGreaterOrEqual branches on unsigned higher or same, carry set (BHS,
	// also BCS).
	ConditionUnsignedGreaterOrEqual Condition = "HS"

	// ConditionNegative branches when N is set (BMI).
	ConditionNegative Condition = "MI"

	// ConditionNotNegative branches when N is clear (BPL).
	ConditionNotNegative Condition = "PL"

	// ConditionOverflow branches when V is set (BVS).
	ConditionOverflow Condition = "VS"

	// ConditionNoOverflow branches when V is clear (BVC).
	ConditionNoOverflow Condition = "VC"

	// ConditionCarrySet branches when C is set (BCS), the same test as
	// ConditionUnsignedGreaterOrEqual.
	ConditionCarrySet Condition = "CS"

	// ConditionCarryClear branches when C is clear (BCC), the same test as
	// ConditionUnsignedLess.
	ConditionCarryClear Condition = "CC"
)

var (
	// conditionSpellings lists every conditional branch suffix the Go arm64 assembler
	// accepts.
	conditionSpellings = map[Condition]struct{}{
		ConditionEqual: {}, ConditionNotEqual: {}, ConditionLess: {}, ConditionLessOrEqual: {},
		ConditionGreater: {}, ConditionGreaterOrEqual: {}, ConditionUnsignedLess: {},
		ConditionUnsignedLessOrEqual: {}, ConditionUnsignedGreater: {},
		ConditionUnsignedGreaterOrEqual: {}, ConditionNegative: {}, ConditionNotNegative: {},
		ConditionOverflow: {}, ConditionNoOverflow: {}, ConditionCarrySet: {},
		ConditionCarryClear: {},
	}
)

// Valid reports whether the Go arm64 assembler accepts B<c> as a conditional branch.
//
// Returns bool which is true for a known condition suffix.
func (c Condition) Valid() bool {
	_, ok := conditionSpellings[c]
	return ok
}
