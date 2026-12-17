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

package vm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"buf.build/go/hyperpb/internal/tdp/vm"
)

func TestRelocatePageBoundarySubsliceNoCapAmplification(t *testing.T) {
	t.Parallel()

	// Simulate a small payload sliced out of a 1 MiB pooled buffer (such as
	// google.golang.org/grpc/mem.DefaultBufferPool).
	backing := make([]byte, 1<<20)
	copy(backing, "hello-world-payload")
	sub := backing[:19]

	relocated := vm.RelocatePageBoundary(sub, true)
	assert.Equal(t, sub, relocated)
	assert.GreaterOrEqual(t, cap(relocated)-len(relocated), 9)
	assert.Less(t, cap(relocated), 1024, "must not allocate based on backing cap(data)")

	// Mutating the original backing buffer must not affect the relocated copy.
	backing[0] = 'X'
	assert.Equal(t, byte('h'), relocated[0])
}
