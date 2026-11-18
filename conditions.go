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

package asmgen

// TestCondition selects whether a test-and-branch operation branches on zero or non-zero.
type TestCondition string

const (
	// TestZero branches when the tested register is zero.
	TestZero TestCondition = "ZERO"

	// TestNonZero branches when the tested register is not zero.
	TestNonZero TestCondition = "NONZERO"
)

// Valid reports whether the condition is one of the defined test conditions.
//
// Returns bool which is true for TestZero and TestNonZero.
func (c TestCondition) Valid() bool {
	return c == TestZero || c == TestNonZero
}
