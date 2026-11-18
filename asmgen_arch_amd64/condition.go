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

// Condition is the suffix of a Go amd64 conditional jump, such as "EQ" in JEQ.
//
// Alternate spellings accepted by the Go assembler are also valid.
type Condition string

const (
	// ConditionEqual branches when ZF is set (JEQ).
	ConditionEqual Condition = "EQ"

	// ConditionNotEqual branches when ZF is clear (JNE).
	ConditionNotEqual Condition = "NE"

	// ConditionLess branches on signed less than (JLT).
	ConditionLess Condition = "LT"

	// ConditionLessOrEqual branches on signed less than or equal (JLE).
	ConditionLessOrEqual Condition = "LE"

	// ConditionGreater branches on signed greater than (JGT).
	ConditionGreater Condition = "GT"

	// ConditionGreaterOrEqual branches on signed greater than or equal (JGE).
	ConditionGreaterOrEqual Condition = "GE"

	// ConditionUnsignedLess branches on unsigned below, carry set (JCS).
	ConditionUnsignedLess Condition = "CS"

	// ConditionUnsignedLessOrEqual branches on unsigned below or equal (JLS).
	ConditionUnsignedLessOrEqual Condition = "LS"

	// ConditionUnsignedGreater branches on unsigned above (JHI).
	ConditionUnsignedGreater Condition = "HI"

	// ConditionUnsignedGreaterOrEqual branches on unsigned above or equal, carry clear
	// (JCC).
	ConditionUnsignedGreaterOrEqual Condition = "CC"

	// ConditionNegative branches when SF is set (JMI).
	ConditionNegative Condition = "MI"

	// ConditionNotNegative branches when SF is clear (JPL).
	ConditionNotNegative Condition = "PL"

	// ConditionOverflow branches when OF is set (JOS).
	ConditionOverflow Condition = "OS"

	// ConditionNoOverflow branches when OF is clear (JOC).
	ConditionNoOverflow Condition = "OC"

	// ConditionParity branches when PF is set (JPS), which UCOMISD uses to flag an unordered
	// comparison.
	ConditionParity Condition = "PS"

	// ConditionNoParity branches when PF is clear (JPC).
	ConditionNoParity Condition = "PC"
)

var (
	// conditionSpellings lists every conditional jump suffix the Go amd64 assembler accepts,
	// canonical and alternate.
	conditionSpellings = map[Condition]struct{}{
		ConditionEqual: {}, ConditionNotEqual: {}, ConditionLess: {}, ConditionLessOrEqual: {},
		ConditionGreater: {}, ConditionGreaterOrEqual: {}, ConditionUnsignedLess: {},
		ConditionUnsignedLessOrEqual: {}, ConditionUnsignedGreater: {},
		ConditionUnsignedGreaterOrEqual: {}, ConditionNegative: {}, ConditionNotNegative: {},
		ConditionOverflow: {}, ConditionNoOverflow: {}, ConditionParity: {}, ConditionNoParity: {},
		"A": {}, "AE": {}, "B": {}, "BE": {}, "C": {}, "E": {}, "G": {}, "HS": {}, "L": {},
		"LO": {}, "NA": {}, "NAE": {}, "NB": {}, "NBE": {}, "NC": {}, "NG": {}, "NGE": {},
		"NL": {}, "NLE": {}, "NO": {}, "NP": {}, "NS": {}, "NZ": {}, "O": {}, "P": {},
		"PE": {}, "PO": {}, "S": {}, "Z": {},
	}
)

// Valid reports whether the Go amd64 assembler accepts J<c> as a conditional jump.
//
// Returns bool which is true for a canonical or alternate condition suffix.
func (c Condition) Valid() bool {
	_, ok := conditionSpellings[c]
	return ok
}
