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

	"github.com/stretchr/testify/require"

	"piko.sh/asmgen"
	"piko.sh/asmgen/asmgen_arch_ppc64"
	"piko.sh/asmgen/internal/asmprobe"
)

func TestEveryConditionSpellingAssembles(t *testing.T) {
	t.Parallel()

	conditions := []asmgen_arch_ppc64.Condition{
		asmgen_arch_ppc64.ConditionEqual,
		asmgen_arch_ppc64.ConditionNotEqual,
		asmgen_arch_ppc64.ConditionLess,
		asmgen_arch_ppc64.ConditionLessOrEqual,
		asmgen_arch_ppc64.ConditionGreater,
		asmgen_arch_ppc64.ConditionGreaterOrEqual,
		asmgen_arch_ppc64.ConditionOverflow,
		asmgen_arch_ppc64.ConditionNoOverflow,
	}

	architecture := asmgen_arch_ppc64.NewLittleEndian()
	emitter := asmgen.NewEmitter()
	emitter.Line("TEXT \xc2\xb7conditions(SB), $0-0")
	for _, condition := range conditions {
		architecture.BranchIf(emitter, condition, "done")
		architecture.BranchIfConditionRegister(emitter, condition, "CR6", "done")
	}
	emitter.Label("done")
	architecture.Return(emitter)
	require.NoError(t, emitter.Err())

	for _, goarch := range []string{"ppc64le", "ppc64"} {
		t.Run(goarch, func(t *testing.T) {
			t.Parallel()
			asmprobe.Assemble(t, goarch, nil, emitter.String())
		})
	}
}
