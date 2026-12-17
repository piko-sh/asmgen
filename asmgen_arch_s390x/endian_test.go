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

package asmgen_arch_s390x_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_s390x"
)

func TestScalarEndianAndBitHelpers(t *testing.T) {
	t.Parallel()

	arch := asmgen_arch_s390x.New()
	e := asmgen.NewEmitter()
	arch.LoadLittleEndian64(e, "(R2)", "R3")
	arch.StoreLittleEndian64(e, "R3", "(R2)")
	arch.LoadLittleEndian32ZeroExtend(e, "(R2)", "R3")
	arch.LoadLittleEndian32SignExtend(e, "(R2)", "R3")
	arch.StoreLittleEndian32(e, "R3", "(R2)")
	arch.LoadLittleEndian16ZeroExtend(e, "(R2)", "R3")
	arch.LoadLittleEndian16SignExtend(e, "(R2)", "R3")
	arch.StoreLittleEndian16(e, "R3", "(R2)")
	arch.LoadBigEndian64(e, "(R2)", "R3")
	arch.StoreBigEndian64(e, "R3", "(R2)")
	arch.LoadBigEndian32ZeroExtend(e, "(R2)", "R3")
	arch.LoadBigEndian32SignExtend(e, "(R2)", "R3")
	arch.StoreBigEndian32(e, "R3", "(R2)")
	arch.LoadBigEndian16ZeroExtend(e, "(R2)", "R3")
	arch.LoadBigEndian16SignExtend(e, "(R2)", "R3")
	arch.StoreBigEndian16(e, "R3", "(R2)")
	arch.ByteSwap64(e, "R2", "R3")
	arch.ByteSwap32ZeroExtend(e, "R2", "R3")
	arch.ByteSwap16ZeroExtend(e, "R2", "R3")
	arch.CountLeadingZeros64(e, "R2", "R4")
	arch.CountTrailingZeros64(e, "R2", "R6", "R4")
	arch.PopulationCount64(e, "R2", "R6", "R4")

	require.NoError(t, e.Err())
	assert.Contains(t, e.String(), "\tMOVWBR  (R2), R3\n\tMOVWZ   R3, R3\n")
	assert.Contains(t, e.String(), "\tMOVHBR  (R2), R3\n\tMOVHZ   R3, R3\n")
	assert.Contains(t, e.String(), "\tMOVW    (R2), R3\n")
	assert.Contains(t, e.String(), "\tMOVH    (R2), R3\n")
	assert.Contains(t, e.String(), "\tMOVWBR  R2, R3\n\tMOVWZ   R3, R3\n\tSRD     $16, R3\n")
	assert.Contains(t, e.String(), "\tFLOGR   R2, R4\n")
	assert.Contains(t, e.String(), "\tPOPCNT  R2, R4\n")
	require.NoError(t, arch.ValidateHandler(t.Context(), "endian", e.String()))

	bit, err := asmgen_arch_s390x.BitIndexFromLeastSignificantBit(0)
	require.NoError(t, err)
	assert.Equal(t, 63, bit)
	bit, err = asmgen_arch_s390x.BitIndexFromLeastSignificantBit(63)
	require.NoError(t, err)
	assert.Equal(t, 0, bit)
	_, err = asmgen_arch_s390x.BitIndexFromLeastSignificantBit(-1)
	require.ErrorIs(t, err, asmgen_arch_s390x.ErrInvalidOperand)
	_, err = asmgen_arch_s390x.BitIndexFromLeastSignificantBit(64)
	require.ErrorIs(t, err, asmgen_arch_s390x.ErrInvalidOperand)

	assert.Equal(t, []byte{1, 0, 3, 2, 5, 4, 7, 6, 9, 8, 11, 10, 13, 12, 15, 14}, asmgen_arch_s390x.PermuteSwap16x8Bytes())
	assert.Equal(t, []byte{3, 2, 1, 0, 7, 6, 5, 4, 11, 10, 9, 8, 15, 14, 13, 12}, asmgen_arch_s390x.PermuteSwap32x4Bytes())
	assert.Equal(t, []byte{7, 6, 5, 4, 3, 2, 1, 0, 15, 14, 13, 12, 11, 10, 9, 8}, asmgen_arch_s390x.PermuteSwap64x2Bytes())
	assert.Equal(t, []byte{15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0}, asmgen_arch_s390x.PermuteReverse16Bytes())
}

func TestVectorEndianLoadStoreZ13VsZ15(t *testing.T) {
	t.Parallel()

	z13 := asmgen_arch_s390x.New()
	emitterZ13 := asmgen.NewEmitter()
	z13.LoadVectorLittleEndian16(emitterZ13, 0, "R2", "", "V16", "V17")
	z13.StoreVectorLittleEndian16(emitterZ13, "V17", "V16", "V18", 16, "R2", "R3")
	z13.LoadVectorLittleEndian32(emitterZ13, 0, "R2", "", "V16", "V17")
	z13.StoreVectorLittleEndian32(emitterZ13, "V17", "V16", "V18", 0, "R2", "")
	z13.LoadVectorLittleEndian64(emitterZ13, 0, "R2", "", "V16", "V17")
	z13.StoreVectorLittleEndian64(emitterZ13, "V17", "V16", "V18", 0, "R2", "")
	require.NoError(t, emitterZ13.Err())
	assert.Contains(t, emitterZ13.String(), "\tVL      (R2), V17\n\tVPERM   V17, V17, V16, V17\n")
	assert.Contains(t, emitterZ13.String(), "\tVST     V18, 16(R2)(R3*1)\n")
	require.NoError(t, z13.ValidateHandler(t.Context(), "z13vec", emitterZ13.String()))

	z15 := asmgen_arch_s390x.New(asmgen_arch_s390x.WithFeatureLevel(asmgen_arch_s390x.FeatureZ15VXE2))
	emitterZ15 := asmgen.NewEmitter()
	z15.LoadVectorLittleEndian16(emitterZ15, 0, "R2", "", "", "V17")
	z15.StoreVectorLittleEndian16(emitterZ15, "V17", "", "", 16, "R2", "R3")
	z15.LoadVectorLittleEndian32(emitterZ15, 0, "R2", "", "", "V17")
	z15.StoreVectorLittleEndian32(emitterZ15, "V17", "", "", 0, "R2", "")
	z15.LoadVectorLittleEndian64(emitterZ15, 0, "R2", "", "", "V17")
	z15.StoreVectorLittleEndian64(emitterZ15, "V17", "", "", 0, "R2", "")
	require.NoError(t, emitterZ15.Err())
	assert.Contains(t, emitterZ15.String(), "VLBRH")
	assert.Contains(t, emitterZ15.String(), "VSTBRH")
	assert.Contains(t, emitterZ15.String(), "VLBRF")
	assert.Contains(t, emitterZ15.String(), "VLBRG")
	require.NoError(t, z15.ValidateHandler(t.Context(), "z15vec", emitterZ15.String()))
}

func TestEndianHelperRejectsInvalidArguments(t *testing.T) {
	t.Parallel()

	z13 := asmgen_arch_s390x.New()
	cases := []func(e *asmgen.Emitter){
		func(e *asmgen.Emitter) { z13.CountLeadingZeros64(e, "R2", "R3") },
		func(e *asmgen.Emitter) { z13.CountLeadingZeros64(e, "R2", "R10") },
		func(e *asmgen.Emitter) { z13.CountTrailingZeros64(e, "R2", "R5", "R4") },
		func(e *asmgen.Emitter) { z13.CountTrailingZeros64(e, "R2", "R2", "R4") },
		func(e *asmgen.Emitter) { z13.CountTrailingZeros64(e, "R2", "R6", "R3") },
		func(e *asmgen.Emitter) { z13.PopulationCount64(e, "R2", "R4", "R4") },
		func(e *asmgen.Emitter) { z13.LoadVectorLittleEndian32(e, 4096, "R2", "", "V16", "V17") },
		func(e *asmgen.Emitter) { z13.LoadVectorLittleEndian32(e, 0, "R0", "", "V16", "V17") },
		func(e *asmgen.Emitter) { z13.LoadVectorLittleEndian32(e, 0, "R2", "R0", "V16", "V17") },
		func(e *asmgen.Emitter) { z13.LoadVectorLittleEndian32(e, 0, "R2", "", "", "V17") },
		func(e *asmgen.Emitter) { z13.LoadVectorLittleEndian32(e, 0, "R2", "", "V16", "V16") },
		func(e *asmgen.Emitter) { z13.StoreVectorLittleEndian32(e, "V17", "V16", "", 0, "R2", "") },
		func(e *asmgen.Emitter) { z13.StoreVectorLittleEndian32(e, "V17", "V16", "V16", 0, "R2", "") },
		func(e *asmgen.Emitter) { z13.StoreVectorLittleEndian32(e, "V17", "V16", "V17", 0, "R2", "") },
		func(e *asmgen.Emitter) { z13.StoreVectorLittleEndian32(e, "V17", "V16", "V18", -1, "R2", "") },
		func(e *asmgen.Emitter) { z13.StoreVectorLittleEndian32(e, "V17", "V16", "V18", 0, "R0", "") },
		func(e *asmgen.Emitter) { z13.StoreVectorLittleEndian32(e, "V17", "V16", "V18", 0, "R2", "R0") },
	}
	for _, call := range cases {
		e := asmgen.NewEmitter()
		call(e)
		require.ErrorIs(t, e.Err(), asmgen.ErrHandlerEmission)
	}
}
