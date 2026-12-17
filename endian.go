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
	"fmt"
)

const (
	// unknownName is the string representation of an unspecified byte order.
	unknownName = "unknown"

	// byteOrderErrorFormat wraps ErrInvalidByteOrder with a byte order description.
	byteOrderErrorFormat = "%w: %s"
)

// ByteOrder identifies the in-memory byte order of a target architecture.
type ByteOrder uint8

const (
	// ByteOrderUnknown indicates an unspecified or dual-endian target such as ppc64x.
	ByteOrderUnknown ByteOrder = iota

	// LittleEndian stores the least significant byte at the lowest memory address.
	LittleEndian

	// BigEndian stores the most significant byte at the lowest memory address.
	BigEndian
)

// ByteOrder returns the native byte order of the architecture, or ByteOrderUnknown for
// dual-endian or unknown targets.
//
// Returns ByteOrder which is LittleEndian, BigEndian or ByteOrderUnknown.
func (a Architecture) ByteOrder() ByteOrder {
	switch a {
	case ArchitectureAMD64, ArchitectureARM64, ArchitectureWASM, ArchitecturePPC64LE:
		return LittleEndian
	case ArchitecturePPC64, ArchitectureS390X:
		return BigEndian
	default:
		return ByteOrderUnknown
	}
}

// Valid reports whether the byte order is LittleEndian or BigEndian.
//
// Returns bool which is true for a concrete byte order.
func (b ByteOrder) Valid() bool {
	return b == LittleEndian || b == BigEndian
}

// String returns a human-readable name for the byte order.
//
// Returns string which is "little-endian", "big-endian" or "unknown".
func (b ByteOrder) String() string {
	switch b {
	case LittleEndian:
		return "little-endian"
	case BigEndian:
		return "big-endian"
	default:
		return unknownName
	}
}

// IsLittleEndian reports whether the byte order is LittleEndian.
//
// Returns bool which is true for LittleEndian.
func (b ByteOrder) IsLittleEndian() bool {
	return b == LittleEndian
}

// IsBigEndian reports whether the byte order is BigEndian.
//
// Returns bool which is true for BigEndian.
func (b ByteOrder) IsBigEndian() bool {
	return b == BigEndian
}

// Binary returns the matching encoding/binary byte order.
//
// Returns binary.ByteOrder which encodes and decodes values in this order.
// Returns error which wraps ErrInvalidByteOrder when the byte order is unknown.
func (b ByteOrder) Binary() (binary.ByteOrder, error) {
	switch b {
	case LittleEndian:
		return binary.LittleEndian, nil
	case BigEndian:
		return binary.BigEndian, nil
	default:
		return nil, fmt.Errorf(byteOrderErrorFormat, ErrInvalidByteOrder, b)
	}
}
