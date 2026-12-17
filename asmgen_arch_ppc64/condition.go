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

// Condition names a PowerPC branch suffix such as EQ in BEQ.
//
// Signed and unsigned comparisons both use LT, LE, GT and GE. The comparison instruction
// selects the signedness.
type Condition string

const (
	// ConditionEqual branches when the CR EQ bit is set (BEQ).
	ConditionEqual Condition = "EQ"

	// ConditionNotEqual branches when the CR EQ bit is clear (BNE).
	ConditionNotEqual Condition = "NE"

	// ConditionLess branches when the CR LT bit is set (BLT).
	ConditionLess Condition = "LT"

	// ConditionLessOrEqual branches when the CR GT bit is clear (BLE). After FCMPU this also
	// branches when the comparison is unordered (NaN).
	ConditionLessOrEqual Condition = "LE"

	// ConditionGreater branches when the CR GT bit is set (BGT).
	ConditionGreater Condition = "GT"

	// ConditionGreaterOrEqual branches when the CR LT bit is clear (BGE). After FCMPU this
	// also branches when the comparison is unordered (NaN).
	ConditionGreaterOrEqual Condition = "GE"

	// ConditionOverflow branches when the CR SO or floating-point FU bit is set (BVS).
	ConditionOverflow Condition = "VS"

	// ConditionNoOverflow branches when the CR SO or floating-point FU bit is clear (BVC).
	ConditionNoOverflow Condition = "VC"
)

var (
	// conditionSpellings lists every conditional branch suffix accepted by Go's ppc64
	// assembler.
	conditionSpellings = map[Condition]struct{}{
		ConditionEqual: {}, ConditionNotEqual: {}, ConditionLess: {}, ConditionLessOrEqual: {},
		ConditionGreater: {}, ConditionGreaterOrEqual: {}, ConditionOverflow: {},
		ConditionNoOverflow: {},
	}
)

// Valid reports whether Go's ppc64 assembler accepts B<c> as a conditional branch.
//
// Returns bool which is true for a known condition suffix.
func (c Condition) Valid() bool {
	_, ok := conditionSpellings[c]
	return ok
}
