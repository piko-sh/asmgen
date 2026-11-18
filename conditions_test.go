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

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTestConditionValid(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		condition TestCondition
		expected  bool
	}{
		{name: "zero", condition: TestZero, expected: true},
		{name: "non-zero", condition: TestNonZero, expected: true},
		{name: "lower case is unknown", condition: "zero", expected: false},
		{name: "empty is unknown", condition: "", expected: false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expected, testCase.condition.Valid())
		})
	}
}
