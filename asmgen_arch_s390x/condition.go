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

// Condition is a conditional branch selector for Go's s390x assembler.
//
// BVC is intentionally not a valid Condition because Go's s390x assembler silently
// encodes BVC as a no-op (BRC $0). Use ConditionOrdered, which emits BRC $14.
type Condition string

const (
	// ConditionEqual branches when CC == 0 (BEQ).
	ConditionEqual Condition = "EQ"

	// ConditionNotEqual branches when CC != 0 (BNE).
	ConditionNotEqual Condition = "NE"

	// ConditionLess branches on CC == 1, less than for both signed (CMP/CMPW) and unsigned
	// (CMPU/CMPWU) comparisons (BLT).
	ConditionLess Condition = "LT"

	// ConditionLessOrEqual branches on CC == 0 or 1, less or equal for both signed and
	// unsigned comparisons (BLE).
	ConditionLessOrEqual Condition = "LE"

	// ConditionGreater branches on CC == 2, greater than for both signed and unsigned
	// comparisons (BGT).
	ConditionGreater Condition = "GT"

	// ConditionGreaterOrEqual branches on CC == 0 or 2, greater or equal for both signed and
	// unsigned comparisons (BGE).
	ConditionGreaterOrEqual Condition = "GE"

	// ConditionLessOrUnordered branches on CC == 1 or CC == 3, less than or unordered NaN
	// (BLTU). Unsigned integer CMPU/CMPWU comparisons branch with ConditionLess.
	ConditionLessOrUnordered Condition = "LTU"

	// ConditionLessOrEqualOrUnordered branches on CC == 0, 1 or 3, less or equal or
	// unordered NaN (BLEU). Unsigned integer CMPU/CMPWU comparisons branch with
	// ConditionLessOrEqual.
	ConditionLessOrEqualOrUnordered Condition = "LEU"

	// ConditionOverflow branches when CC == 3, overflow or unordered NaN (BVS).
	ConditionOverflow Condition = "VS"

	// ConditionOrdered branches on condition codes 0 through 2 with BRC $14 for ordered
	// comparisons or arithmetic without overflow.
	ConditionOrdered Condition = "ORDERED"
)

var (
	// conditionSpellings lists every supported s390x Condition value.
	conditionSpellings = map[Condition]struct{}{
		ConditionEqual: {}, ConditionNotEqual: {}, ConditionLess: {}, ConditionLessOrEqual: {},
		ConditionGreater: {}, ConditionGreaterOrEqual: {}, ConditionLessOrUnordered: {},
		ConditionLessOrEqualOrUnordered: {}, ConditionOverflow: {}, ConditionOrdered: {},
	}
)

// Valid reports whether the condition is a valid s390x branch condition.
//
// Returns bool which is true for a known condition value.
func (c Condition) Valid() bool {
	_, ok := conditionSpellings[c]
	return ok
}
