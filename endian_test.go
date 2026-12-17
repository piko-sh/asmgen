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
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestArchitectureByteOrder(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		architecture Architecture
		expected     ByteOrder
	}{
		{architecture: ArchitectureAMD64, expected: LittleEndian},
		{architecture: ArchitectureARM64, expected: LittleEndian},
		{architecture: ArchitectureWASM, expected: LittleEndian},
		{architecture: ArchitecturePPC64LE, expected: LittleEndian},
		{architecture: ArchitecturePPC64, expected: BigEndian},
		{architecture: ArchitectureS390X, expected: BigEndian},
		{architecture: ArchitecturePPC64X, expected: ByteOrderUnknown},
		{architecture: Architecture("mips"), expected: ByteOrderUnknown},
	}
	for _, testCase := range testCases {
		t.Run(string(testCase.architecture), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, testCase.expected, testCase.architecture.ByteOrder())
		})
	}
}

func TestByteOrderProperties(t *testing.T) {
	t.Parallel()

	assert.True(t, LittleEndian.Valid())
	assert.True(t, LittleEndian.IsLittleEndian())
	assert.False(t, LittleEndian.IsBigEndian())
	assert.Equal(t, "little-endian", LittleEndian.String())
	binaryLE, err := LittleEndian.Binary()
	require.NoError(t, err)
	assert.Equal(t, binary.LittleEndian, binaryLE)

	assert.True(t, BigEndian.Valid())
	assert.False(t, BigEndian.IsLittleEndian())
	assert.True(t, BigEndian.IsBigEndian())
	assert.Equal(t, "big-endian", BigEndian.String())
	binaryBE, err := BigEndian.Binary()
	require.NoError(t, err)
	assert.Equal(t, binary.BigEndian, binaryBE)

	for _, invalid := range []ByteOrder{ByteOrderUnknown, ByteOrder(99)} {
		assert.False(t, invalid.Valid())
		assert.False(t, invalid.IsLittleEndian())
		assert.False(t, invalid.IsBigEndian())
		assert.Equal(t, "unknown", invalid.String())
		_, err := invalid.Binary()
		require.ErrorIs(t, err, ErrInvalidByteOrder)
	}
}
