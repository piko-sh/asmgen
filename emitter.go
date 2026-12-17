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
	"bytes"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// dataWordSize is the width in bytes of each DATA directive emitted by DataTable.
	dataWordSize = 8

	// dataWord32Size is the width in bytes of a 32-bit DATA directive.
	dataWord32Size = 4

	// dataWord16Size is the width in bytes of a 16-bit DATA directive.
	dataWord16Size = 2

	// dataByteSize is the width in bytes of a single-byte DATA directive.
	dataByteSize = 1

	// hexBase is the base used to format DATA directive immediates.
	hexBase = 16

	// OperandSeparator separates consecutive operands of one assembly instruction.
	OperandSeparator = ", "

	// SymbolBaseSuffix follows a symbol name to address it relative to the static base
	// pseudo-register, as in "table<>(SB)".
	SymbolBaseSuffix = "(SB)"
)

// Emitter writes Plan 9 assembly text to an internal buffer. It provides convenience
// methods for common assembly formatting patterns but performs no validation or
// transformation; callers are responsible for producing correctly formatted text.
//
// The emitter intentionally has no formatting intelligence. It writes exactly what it is
// told. This is critical for character-by-character matching against existing
// hand-written assembly files.
type Emitter struct {
	// failures collects the errors recorded with Fail, in the order they were recorded.
	failures []error

	// buffer accumulates the emitted assembly text.
	buffer bytes.Buffer
}

// NewEmitter creates a new assembly text emitter with an empty buffer.
//
// Returns *Emitter ready for use.
func NewEmitter() *Emitter {
	return &Emitter{failures: nil, buffer: bytes.Buffer{}}
}

// Instruction emits a tab-indented instruction line.
//
// Takes parts (...string) which are concatenated to form the instruction text.
func (e *Emitter) Instruction(parts ...string) {
	_ = e.buffer.WriteByte('\t')
	for _, part := range parts {
		_, _ = e.buffer.WriteString(part)
	}
	_ = e.buffer.WriteByte('\n')
}

// Columned emits a tab-indented instruction whose operands start at a fixed column.
//
// The mnemonic is followed by enough spaces to reach width characters, and always at
// least one, so a mnemonic as long as the column is still separated from its operands.
// The mnemonic is measured in runes, and a width of zero or less yields the single
// separating space. Operands are omitted, along with the padding, when empty.
//
// Takes width (int) which is the column at which operands start.
// Takes mnemonic (string) which is the instruction name.
// Takes operands (string) which is the operand text, or empty for none.
func (e *Emitter) Columned(width int, mnemonic string, operands string) {
	if operands == "" {
		e.Instruction(mnemonic)
		return
	}
	padding := max(1, width-utf8.RuneCountInString(mnemonic))
	e.Instruction(mnemonic, strings.Repeat(" ", padding), operands)
}

// DataTable emits a table of 64-bit words with DATA and GLOBL directives.
//
// Empty tables, invalid symbols and invalid flags record a failure and emit nothing. The
// byte size must fit in an int.
//
// Takes symbol (string) which names the table, with a "<>" suffix for a file-local
// symbol.
// Takes flags (string) which supplies the GLOBL flags, such as "RODATA|NOPTR".
// Takes values ([]uint64) which lists the table words in order.
func (e *Emitter) DataTable(symbol string, flags string, values []uint64) {
	if !e.validateDataHeader("data table", symbol, flags) {
		return
	}
	if len(values) == 0 {
		e.Fail("data table %s has no values", symbol)
		return
	}
	if len(values) > math.MaxInt/dataWordSize {
		e.Fail("data table %s byte size overflows int", symbol)
		return
	}
	for index, value := range values {
		offset := strconv.Itoa(index * dataWordSize)
		e.Line("DATA " + symbol + "+" + offset + "(SB)/8, $0x" + strconv.FormatUint(value, hexBase))
	}
	size := strconv.Itoa(len(values) * dataWordSize)
	e.Line("GLOBL " + symbol + "(SB), " + flags + ", $" + size)
}

// DataBytes emits DATA and GLOBL directives that preserve the byte sequence on both
// little-endian and big-endian targets.
//
// Empty tables, invalid symbols and invalid flags record a failure and emit nothing. An
// unknown byte order also fails before emission.
//
// Takes symbol (string) which names the table, with a "<>" suffix for a file-local
// symbol.
// Takes flags (string) which supplies the GLOBL flags, such as "RODATA|NOPTR".
// Takes order (ByteOrder) which selects the target byte order.
// Takes data ([]byte) which holds the bytes in memory order.
func (e *Emitter) DataBytes(symbol string, flags string, order ByteOrder, data []byte) {
	if !e.validateDataHeader("data bytes", symbol, flags) {
		return
	}
	if len(data) == 0 {
		e.Fail("data bytes %s has no values", symbol)
		return
	}
	binaryOrder, err := order.Binary()
	if err != nil {
		e.Fail("data bytes %s: %w", symbol, err)
		return
	}
	offset := 0
	for len(data)-offset >= dataWordSize {
		value := binaryOrder.Uint64(data[offset : offset+dataWordSize])
		e.Line("DATA " + symbol + "+" + strconv.Itoa(offset) + "(SB)/8, $0x" + strconv.FormatUint(value, hexBase))
		offset += dataWordSize
	}
	if len(data)-offset >= dataWord32Size {
		value := uint64(binaryOrder.Uint32(data[offset : offset+dataWord32Size]))
		e.Line("DATA " + symbol + "+" + strconv.Itoa(offset) + "(SB)/4, $0x" + strconv.FormatUint(value, hexBase))
		offset += dataWord32Size
	}
	if len(data)-offset >= dataWord16Size {
		value := uint64(binaryOrder.Uint16(data[offset : offset+dataWord16Size]))
		e.Line("DATA " + symbol + "+" + strconv.Itoa(offset) + "(SB)/2, $0x" + strconv.FormatUint(value, hexBase))
		offset += dataWord16Size
	}
	if len(data)-offset >= dataByteSize {
		value := uint64(data[offset])
		e.Line("DATA " + symbol + "+" + strconv.Itoa(offset) + "(SB)/1, $0x" + strconv.FormatUint(value, hexBase))
	}
	e.Line("GLOBL " + symbol + "(SB), " + flags + ", $" + strconv.Itoa(len(data)))
}

// Fail records a generation error against the text being emitted.
//
// Every recorded error wraps ErrHandlerEmission, and a %w verb in format wraps its
// argument as fmt.Errorf does.
//
// Takes format (string) which is the fmt format of the error message.
// Takes arguments (...any) which are the format arguments.
func (e *Emitter) Fail(format string, arguments ...any) {
	e.failures = append(e.failures, fmt.Errorf("%w: %w", ErrHandlerEmission, fmt.Errorf(format, arguments...)))
}

// RequireOperands rejects empty and whitespace-only operands.
//
// Takes operation (string) which names the helper or instruction for the failure message.
// Takes operands (...string) which are the operand texts to check.
//
// Returns bool which is true when every operand is non-blank, and false after recording
// one failure wrapping ErrHandlerEmission that names the first blank operand.
func (e *Emitter) RequireOperands(operation string, operands ...string) bool {
	for index, operand := range operands {
		if strings.TrimSpace(operand) == "" {
			e.Fail("%s requires non-empty operands; operand %d of %d is blank", operation, index+1, len(operands))
			return false
		}
	}
	return true
}

// Err returns the errors recorded with Fail, joined, or nil when there are none.
//
// Returns error which joins every recorded failure.
func (e *Emitter) Err() error {
	return errors.Join(e.failures...)
}

// Label emits a label on its own line, followed by a newline.
//
// Takes name (string) which is the label identifier.
func (e *Emitter) Label(name string) {
	_, _ = e.buffer.WriteString(name)
	_, _ = e.buffer.WriteString(":\n")
}

// Comment emits a non-indented comment block, prefixing every line with "//".
//
// Takes text (string) which is the comment body.
func (e *Emitter) Comment(text string) {
	e.emitCommentLines("", text)
}

// IndentedComment emits a tab-indented comment block, prefixing every line with "\t//".
//
// Takes text (string) which is the comment body.
func (e *Emitter) IndentedComment(text string) {
	e.emitCommentLines("\t", text)
}

// Blank emits a single blank line.
func (e *Emitter) Blank() {
	_ = e.buffer.WriteByte('\n')
}

// Line emits a raw line of text followed by a newline.
//
// Takes text (string) which is written verbatim before the newline.
func (e *Emitter) Line(text string) {
	_, _ = e.buffer.WriteString(text)
	_ = e.buffer.WriteByte('\n')
}

// Raw writes text to the buffer with no additional formatting.
//
// Takes text (string) which is written verbatim.
func (e *Emitter) Raw(text string) {
	_, _ = e.buffer.WriteString(text)
}

// Bytes exposes the accumulated assembly without copying it.
//
// Do not modify the slice or keep it across writes or calls to Reset.
//
// Returns []byte which aliases the emitter buffer.
func (e *Emitter) Bytes() []byte {
	return e.buffer.Bytes()
}

// String returns the accumulated assembly text as a string.
//
// Returns string containing all emitted text.
func (e *Emitter) String() string {
	return e.buffer.String()
}

// Len returns the number of bytes written so far.
//
// Returns int which is the current buffer length.
func (e *Emitter) Len() int {
	return e.buffer.Len()
}

// Reset clears the buffer and any recorded failures for reuse.
func (e *Emitter) Reset() {
	e.buffer.Reset()
	e.failures = nil
}

// validateDataHeader checks that symbol is a valid data symbol and flags is a non-empty
// single-line string before emitting DATA and GLOBL directives.
//
// Takes kind (string) which names the helper for error context.
// Takes symbol (string) which is the table symbol name.
// Takes flags (string) which is the GLOBL flags string.
//
// Returns bool which is false after recording a failure when symbol or flags is invalid.
func (e *Emitter) validateDataHeader(kind string, symbol string, flags string) bool {
	if !isDataSymbol(symbol) {
		e.Fail("%s has invalid symbol %q", kind, symbol)
		return false
	}
	if strings.TrimSpace(flags) == "" || strings.ContainsAny(flags, lineBreakCharacters) {
		e.Fail("%s %s has invalid GLOBL flags %q", kind, symbol, flags)
		return false
	}
	return true
}

// emitCommentLines formats one or more lines of comment text with an optional leading
// indent and strips any trailing carriage returns.
//
// Takes indent (string) which is "" for Comment or "\t" for IndentedComment.
// Takes text (string) which is the comment text.
func (e *Emitter) emitCommentLines(indent string, text string) {
	for index, line := range strings.Split(text, "\n") {
		if index > 0 {
			_ = e.buffer.WriteByte('\n')
		}
		line = strings.TrimSuffix(line, "\r")
		_, _ = e.buffer.WriteString(indent)
		switch {
		case line == "":
			_, _ = e.buffer.WriteString(commentPrefix)
		case strings.HasPrefix(line, commentPrefix):
			_, _ = e.buffer.WriteString(line)
		default:
			_, _ = e.buffer.WriteString("// ")
			_, _ = e.buffer.WriteString(line)
		}
	}
	_ = e.buffer.WriteByte('\n')
}
