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
	"errors"
	"fmt"
	"strconv"
	"unicode"
)

const (
	// initialDuplicateSuffix is the first numeric suffix appended when a stem repeats.
	initialDuplicateSuffix = 2
)

// Labels allocates names that are unique within one handler or file.
//
// Prefixes must start with a letter or underscore and contain only letters, digits and
// underscores. Stems must be non-empty and contain only letters, digits and underscores.
// Err reports invalid names through ErrInvalidLabel.
//
// Create a Labels with NewLabels. The zero value behaves like NewLabels(""), so its empty
// prefix is recorded as invalid when it first allocates a name.
type Labels struct {
	// used records every name already handed out.
	used map[string]struct{}

	// nextSuffix tracks the next candidate suffix per base name for O(1) allocation.
	nextSuffix map[string]int

	// prefix is joined in front of every stem.
	prefix string

	// failures collects the invalid prefix and stems seen, in order.
	failures []error
}

// NewLabels creates a label allocator whose names start with prefix.
//
// Takes prefix (string) which is usually the handler name.
//
// Returns *Labels ready for use.
func NewLabels(prefix string) *Labels {
	labels := &Labels{used: nil, nextSuffix: nil, prefix: prefix, failures: nil}
	labels.initialise()
	return labels
}

// New returns a fresh label name for the stem.
//
// Takes stem (string) which describes the label's purpose, such as "loop" or "tail". An
// invalid stem is recorded for Err and still produces a unique name.
//
// Returns string which is unique among the names this Labels has returned.
func (l *Labels) New(stem string) string {
	if l.used == nil {
		l.initialise()
	}
	if !isLabelPart(stem) {
		l.failures = append(l.failures, fmt.Errorf("%w: stem %q", ErrInvalidLabel, stem))
	}
	base := l.prefix + "_" + stem
	name := base
	if l.isUsed(name) {
		count := max(initialDuplicateSuffix, l.nextSuffix[base])
		for {
			candidate := base + "_" + strconv.Itoa(count)
			count++
			if !l.isUsed(candidate) {
				name = candidate
				break
			}
		}
		l.nextSuffix[base] = count
	}
	l.used[name] = struct{}{}
	return name
}

// Err returns the label validation failures recorded so far.
//
// Returns error which joins every failure, each wrapping ErrInvalidLabel.
func (l *Labels) Err() error {
	return errors.Join(l.failures...)
}

// initialise creates the name maps and records an invalid prefix, so NewLabels and the
// zero value validate the prefix identically.
func (l *Labels) initialise() {
	l.used = make(map[string]struct{})
	l.nextSuffix = make(map[string]int)
	if !isIdentifier(l.prefix) {
		l.failures = append(l.failures, fmt.Errorf("%w: prefix %q", ErrInvalidLabel, l.prefix))
	}
}

// isUsed reports whether name has already been handed out.
//
// Takes name (string) which is the candidate label.
//
// Returns bool which is true when the name is taken.
func (l *Labels) isUsed(name string) bool {
	_, ok := l.used[name]
	return ok
}

// isLabelPart reports whether text is a non-empty sequence of letters, digits and
// underscores.
//
// Takes text (string) which is the prefix or stem.
//
// Returns bool which is true when the text is usable.
func isLabelPart(text string) bool {
	if text == "" {
		return false
	}
	for _, character := range text {
		if character != '_' && !unicode.IsLetter(character) && !unicode.IsDigit(character) {
			return false
		}
	}
	return true
}
