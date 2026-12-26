// Copyright 2025 Buf Technologies, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package arena_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"buf.build/go/hyperpb/internal/arena"
)

func TestFreeZeroArena(t *testing.T) {
	t.Parallel()

	var a arena.Arena
	// Calling Free on an untouched zero-value Arena must not panic.
	assert.NotPanics(t, func() {
		a.Free()
		a.Free()
	})

	// KeepAlive without any Alloc followed by Free must also be safe.
	buf := make([]byte, 16)
	a.KeepAlive(&buf[0])
	assert.NotPanics(t, func() {
		a.Free()
	})

	// Subsequent allocations and Free calls must still work normally.
	p := a.Alloc(64)
	assert.NotNil(t, p)
	assert.NotPanics(t, func() {
		a.Free()
		a.Free()
	})
}
