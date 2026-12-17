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

package asmgen_arch_ppc64_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_ppc64"
)

func TestScalarEndianLoadsAndStores(t *testing.T) {
	t.Parallel()

	littleEndian := asmgen_arch_ppc64.NewLittleEndian()
	emitterLittleEndian := asmgen.NewEmitter()
	littleEndian.LoadLittleEndian64(emitterLittleEndian, "R3", "", "R4")
	littleEndian.StoreLittleEndian64(emitterLittleEndian, "R4", "R3", "R5")
	littleEndian.LoadLittleEndian32ZeroExtend(emitterLittleEndian, "R3", "", "R4")
	littleEndian.StoreLittleEndian32(emitterLittleEndian, "R4", "R3", "")
	littleEndian.LoadLittleEndian16ZeroExtend(emitterLittleEndian, "R3", "", "R4")
	littleEndian.StoreLittleEndian16(emitterLittleEndian, "R4", "R3", "")
	littleEndian.LoadBigEndian64(emitterLittleEndian, "R3", "", "R4")
	littleEndian.StoreBigEndian64(emitterLittleEndian, "R4", "R3", "R5")
	littleEndian.LoadBigEndian32ZeroExtend(emitterLittleEndian, "R3", "", "R4")
	littleEndian.StoreBigEndian32(emitterLittleEndian, "R4", "R3", "")
	littleEndian.LoadBigEndian16ZeroExtend(emitterLittleEndian, "R3", "", "R4")
	littleEndian.StoreBigEndian16(emitterLittleEndian, "R4", "R3", "")
	require.NoError(t, emitterLittleEndian.Err())
	assert.Contains(t, emitterLittleEndian.String(), "\tMOVD    (R3), R4\n")
	assert.Contains(t, emitterLittleEndian.String(), "\tMOVD    R4, (R3)(R5)\n")
	assert.Contains(t, emitterLittleEndian.String(), "\tMOVDBR  (R3)(R0), R4\n")
	assert.Contains(t, emitterLittleEndian.String(), "\tMOVDBR  R4, (R3)(R5)\n")
	assert.Contains(t, emitterLittleEndian.String(), "\tMOVWBR  (R3)(R0), R4\n")
	assert.Contains(t, emitterLittleEndian.String(), "\tMOVHBR  (R3)(R0), R4\n")
	require.NoError(t, littleEndian.ValidateHandler(t.Context(), "le", emitterLittleEndian.String()))

	bigEndian := asmgen_arch_ppc64.NewBigEndian()
	emitterBigEndian := asmgen.NewEmitter()
	bigEndian.LoadLittleEndian64(emitterBigEndian, "R3", "", "R4")
	bigEndian.StoreLittleEndian64(emitterBigEndian, "R4", "R3", "")
	bigEndian.LoadLittleEndian32ZeroExtend(emitterBigEndian, "R3", "", "R4")
	bigEndian.StoreLittleEndian32(emitterBigEndian, "R4", "R3", "")
	bigEndian.LoadLittleEndian16ZeroExtend(emitterBigEndian, "R3", "", "R4")
	bigEndian.StoreLittleEndian16(emitterBigEndian, "R4", "R3", "")
	bigEndian.LoadBigEndian64(emitterBigEndian, "R3", "", "R4")
	bigEndian.StoreBigEndian64(emitterBigEndian, "R4", "R3", "")
	require.NoError(t, emitterBigEndian.Err())
	assert.Contains(t, emitterBigEndian.String(), "\tMOVDBR  (R3)(R0), R4\n")
	assert.Contains(t, emitterBigEndian.String(), "\tMOVWBR  (R3)(R0), R4\n")
	assert.Contains(t, emitterBigEndian.String(), "\tMOVHBR  (R3)(R0), R4\n")
	assert.Contains(t, emitterBigEndian.String(), "\tMOVD    (R3), R4\n")
	require.NoError(t, bigEndian.ValidateHandler(t.Context(), "be", emitterBigEndian.String()))
}

func TestVectorLoadsStoresAndHelpersAcrossISATiers(t *testing.T) {
	t.Parallel()

	power8LittleEndian := asmgen_arch_ppc64.NewLittleEndian()
	emitterPower8LittleEndian := asmgen.NewEmitter()
	power8LittleEndian.LoadVector128(emitterPower8LittleEndian, "R3", "", "V1")
	power8LittleEndian.StoreVector128(emitterPower8LittleEndian, "V1", "V2", "R4", "R5")
	power8LittleEndian.LoadVector128Unordered64(emitterPower8LittleEndian, "R3", "", "VS1")
	power8LittleEndian.StoreVector128Unordered64(emitterPower8LittleEndian, "VS1", "R4", "")
	power8LittleEndian.ShiftConcatBytes(emitterPower8LittleEndian, "V1", "V2", 3, "V3")
	power8LittleEndian.FirstMatchBit64(emitterPower8LittleEndian, "R3", "R4", "R5")
	power8LittleEndian.FirstMatchByteVector16(emitterPower8LittleEndian, "V1", "V2", "V3", "R6")
	require.NoError(t, emitterPower8LittleEndian.Err())
	assert.Contains(t, emitterPower8LittleEndian.String(), "\tLXVD2X  (R3)(R0), V1\n\tXXPERMDI V1, V1, $2, V1\n")
	assert.Contains(t, emitterPower8LittleEndian.String(), "\tXXPERMDI V1, V1, $2, V2\n\tSTXVD2X V2, (R4)(R5)\n")
	assert.Contains(t, emitterPower8LittleEndian.String(), "\tVSLDOI  $13, V2, V1, V3\n")
	assert.Contains(t, emitterPower8LittleEndian.String(), "\tPOPCNTD R4, R5\n")
	assert.Contains(t, emitterPower8LittleEndian.String(), "\tVBPERMQ V1, V2, V3\n")
	require.NoError(t, power8LittleEndian.ValidateHandler(t.Context(), "p8le", emitterPower8LittleEndian.String()))

	power8BigEndian := asmgen_arch_ppc64.NewBigEndian()
	emitterPower8BigEndian := asmgen.NewEmitter()
	power8BigEndian.LoadVector128(emitterPower8BigEndian, "R3", "", "V1")
	power8BigEndian.StoreVector128(emitterPower8BigEndian, "V1", "", "R4", "")
	power8BigEndian.ShiftConcatBytes(emitterPower8BigEndian, "V1", "V2", 3, "V3")
	power8BigEndian.FirstMatchBit64(emitterPower8BigEndian, "R3", "", "R5")
	require.NoError(t, emitterPower8BigEndian.Err())
	assert.NotContains(t, emitterPower8BigEndian.String(), "XXPERMDI")
	assert.Contains(t, emitterPower8BigEndian.String(), "\tVSLDOI  $3, V1, V2, V3\n")
	assert.Contains(t, emitterPower8BigEndian.String(), "\tCNTLZD  R3, R5\n")
	require.NoError(t, power8BigEndian.ValidateHandler(t.Context(), "p8be", emitterPower8BigEndian.String()))

	power9LittleEndian := asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9))
	emitterPower9LittleEndian := asmgen.NewEmitter()
	power9LittleEndian.LoadVector128(emitterPower9LittleEndian, "R3", "", "V1")
	power9LittleEndian.StoreVector128(emitterPower9LittleEndian, "V1", "", "R4", "R5")
	power9LittleEndian.FirstMatchBit64(emitterPower9LittleEndian, "R3", "", "R5")
	power9LittleEndian.FirstMatchByteVector16(emitterPower9LittleEndian, "V1", "", "", "R6")
	require.NoError(t, emitterPower9LittleEndian.Err())
	assert.Contains(t, emitterPower9LittleEndian.String(), "\tLXVX    R3, R0, V1\n")
	assert.Contains(t, emitterPower9LittleEndian.String(), "\tSTXVX   V1, R4, R5\n")
	assert.Contains(t, emitterPower9LittleEndian.String(), "\tCNTTZD  R3, R5\n")
	assert.Contains(t, emitterPower9LittleEndian.String(), "\tVCTZLSBB V1, R6\n")
	require.NoError(t, power9LittleEndian.ValidateHandler(t.Context(), "p9le", emitterPower9LittleEndian.String()))

	power9BigEndian := asmgen_arch_ppc64.NewBigEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower9))
	emitterPower9BigEndian := asmgen.NewEmitter()
	power9BigEndian.FirstMatchByteVector16(emitterPower9BigEndian, "V1", "", "", "R6")
	require.NoError(t, emitterPower9BigEndian.Err())
	assert.Contains(t, emitterPower9BigEndian.String(), "\tVCLZLSBB V1, R6\n")
	require.NoError(t, power9BigEndian.ValidateHandler(t.Context(), "p9be", emitterPower9BigEndian.String()))
}

func TestByteSwapsAndPermuteTables(t *testing.T) {
	t.Parallel()

	power8 := asmgen_arch_ppc64.NewLittleEndian()
	emitterPower8 := asmgen.NewEmitter()
	power8.ByteSwap64(emitterPower8, "R3", "R4", "R5", "R3")
	power8.ByteSwap32ZeroExtend(emitterPower8, "R3", "R4", "R3")
	power8.ByteSwap16ZeroExtend(emitterPower8, "R3", "R4", "R3")
	require.NoError(t, emitterPower8.Err())
	assert.Contains(t, emitterPower8.String(), "\tRLWNM   $24, R3, $0xffffffff, R4\n"+
		"\tRLWMI   $8, R3, $0x00ff0000, R4\n"+
		"\tRLWMI   $8, R3, $0x000000ff, R4\n"+
		"\tRLDICL  $32, R3, $32, R5\n"+
		"\tRLWNM   $24, R5, $0xffffffff, R3\n"+
		"\tRLWMI   $8, R5, $0x00ff0000, R3\n"+
		"\tRLWMI   $8, R5, $0x000000ff, R3\n"+
		"\tRLDIMI  $32, R4, $0, R3\n")
	require.NoError(t, power8.ValidateHandler(t.Context(), "swap8", emitterPower8.String()))

	power10 := asmgen_arch_ppc64.NewLittleEndian(asmgen_arch_ppc64.WithISA(asmgen_arch_ppc64.ISAPower10))
	emitterPower10 := asmgen.NewEmitter()
	power10.ByteSwap64(emitterPower10, "R3", "", "", "R4")
	power10.ByteSwap32ZeroExtend(emitterPower10, "R3", "", "R4")
	power10.ByteSwap16ZeroExtend(emitterPower10, "R3", "", "R4")
	require.NoError(t, emitterPower10.Err())
	assert.Contains(t, emitterPower10.String(), "\tBRD     R3, R4\n")
	assert.Contains(t, emitterPower10.String(), "\tBRW     R3, R4\n")
	assert.Contains(t, emitterPower10.String(), "\tBRH     R3, R4\n")
	require.NoError(t, power10.ValidateHandler(t.Context(), "swap10", emitterPower10.String()))

	var identity [16]byte
	for index := range identity {
		identity[index] = byte(index)
	}
	littleEndianControl, err := power8.VectorPermuteControlBytes(identity)
	require.NoError(t, err)
	assert.Equal(t, []byte{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}, littleEndianControl)

	bigEndianControl, err := asmgen_arch_ppc64.NewBigEndian().VectorPermuteControlBytes(identity)
	require.NoError(t, err)
	assert.Equal(t, identity[:], bigEndianControl)

	var outOfRange [16]byte
	outOfRange[0] = 32
	_, err = power8.VectorPermuteControlBytes(outOfRange)
	require.ErrorIs(t, err, asmgen.ErrInvalidOption)

	expectedPermute := []byte{7, 15, 23, 31, 39, 47, 55, 63, 71, 79, 87, 95, 103, 111, 119, 127}
	littleEndianPermute, err := power8.FirstMatchBytePermuteBytes()
	require.NoError(t, err)
	assert.Equal(t, expectedPermute, littleEndianPermute)
	bigEndianPermute, err := asmgen_arch_ppc64.NewBigEndian().FirstMatchBytePermuteBytes()
	require.NoError(t, err)
	assert.Equal(t, expectedPermute, bigEndianPermute)
}

func TestSharedAdapterRejectsEndianSensitiveHelpers(t *testing.T) {
	t.Parallel()

	shared := asmgen_arch_ppc64.NewShared()
	calls := []func(e *asmgen.Emitter){
		func(e *asmgen.Emitter) { shared.LoadLittleEndian64(e, "R3", "", "R4") },
		func(e *asmgen.Emitter) { shared.StoreLittleEndian64(e, "R4", "R3", "") },
		func(e *asmgen.Emitter) { shared.LoadVector128(e, "R3", "", "V1") },
		func(e *asmgen.Emitter) { shared.StoreVector128(e, "V1", "V2", "R3", "") },
		func(e *asmgen.Emitter) { shared.ShiftConcatBytes(e, "V1", "V2", 4, "V3") },
		func(e *asmgen.Emitter) { shared.FirstMatchBit64(e, "R3", "R4", "R5") },
		func(e *asmgen.Emitter) { shared.FirstMatchByteVector16(e, "V1", "V2", "V3", "R4") },
	}
	for _, call := range calls {
		emitter := asmgen.NewEmitter()
		call(emitter)
		require.ErrorIs(t, emitter.Err(), asmgen.ErrInvalidByteOrder)
		assert.Empty(t, emitter.String())
	}
	_, err := shared.VectorPermuteControlBytes([16]byte{})
	require.ErrorIs(t, err, asmgen.ErrInvalidByteOrder)
	_, err = shared.FirstMatchBytePermuteBytes()
	require.ErrorIs(t, err, asmgen.ErrInvalidByteOrder)
}

func TestEndianHelperArgumentValidation(t *testing.T) {
	t.Parallel()

	power8 := asmgen_arch_ppc64.NewLittleEndian()
	cases := []func(e *asmgen.Emitter){
		func(e *asmgen.Emitter) { power8.ByteSwap64(e, "R3", "R4", "R4", "R5") },
		func(e *asmgen.Emitter) { power8.ByteSwap64(e, "R3", "R3", "R4", "R5") },
		func(e *asmgen.Emitter) { power8.ByteSwap64(e, "R3", "R4", "R5", "R4") },
		func(e *asmgen.Emitter) { power8.ByteSwap64(e, "R3", "", "R5", "R6") },
		func(e *asmgen.Emitter) { power8.ByteSwap64(e, "", "R4", "R5", "R6") },
		func(e *asmgen.Emitter) { power8.ByteSwap32ZeroExtend(e, "R3", "R4", " ") },
		func(e *asmgen.Emitter) { power8.LoadVector128(e, "R3", "", "") },
		func(e *asmgen.Emitter) { power8.StoreVector128(e, "", "V2", "R3", "") },
		func(e *asmgen.Emitter) { power8.ShiftConcatBytes(e, "V1", "", 4, "V3") },
		func(e *asmgen.Emitter) { power8.FirstMatchBit64(e, "R3", "R4", "") },
		func(e *asmgen.Emitter) { power8.FirstMatchByteVector16(e, "", "V2", "V3", "R4") },
		func(e *asmgen.Emitter) { power8.LoadBigEndian32ZeroExtend(e, "R3", "", "") },
		func(e *asmgen.Emitter) { power8.StoreBigEndian16(e, "", "R3", "") },
		func(e *asmgen.Emitter) { power8.ByteSwap32ZeroExtend(e, "R3", "R3", "R3") },
		func(e *asmgen.Emitter) { power8.ByteSwap16ZeroExtend(e, "R3", "", "R3") },
		func(e *asmgen.Emitter) { power8.StoreVector128(e, "V1", "", "R3", "") },
		func(e *asmgen.Emitter) { power8.StoreVector128(e, "V1", "V1", "R3", "") },
		func(e *asmgen.Emitter) { power8.StoreVector128(e, "V0", "VS32", "R3", "") },
		func(e *asmgen.Emitter) { power8.LoadLittleEndian64(e, "R0", "", "R4") },
		func(e *asmgen.Emitter) { power8.StoreLittleEndian64(e, "R4", "R0", "") },
		func(e *asmgen.Emitter) { power8.LoadVector128(e, "R0", "", "V1") },
		func(e *asmgen.Emitter) { power8.LoadVector128Unordered64(e, "R0", "", "V1") },
		func(e *asmgen.Emitter) { power8.StoreVector128Unordered64(e, "V1", "R0", "") },
		func(e *asmgen.Emitter) { power8.ShiftConcatBytes(e, "V1", "V2", 0, "V3") },
		func(e *asmgen.Emitter) { power8.ShiftConcatBytes(e, "V1", "V2", 16, "V3") },
		func(e *asmgen.Emitter) { power8.FirstMatchBit64(e, "R3", "R3", "R4") },
		func(e *asmgen.Emitter) { power8.FirstMatchByteVector16(e, "V1", "", "V3", "R4") },
		func(e *asmgen.Emitter) { power8.FirstMatchByteVector16(e, "V1", "V2", "V2", "R4") },
	}
	for _, call := range cases {
		emitter := asmgen.NewEmitter()
		call(emitter)
		require.ErrorIs(t, emitter.Err(), asmgen.ErrHandlerEmission)
	}
}
