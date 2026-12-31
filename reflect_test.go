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

package hyperpb_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"

	"buf.build/go/hyperpb"
	testpb "buf.build/go/hyperpb/internal/gen/test"
)

var sink protoreflect.Value

// TestGetScalarAllocs checks that reading scalar fields through protoreflect,
// including the elements of repeated fields, does not allocate.
//
// See https://github.com/bufbuild/hyperpb-go/issues/49.
//
//nolint:paralleltest // AllocsPerRun counts allocations made by every goroutine.
func TestGetScalarAllocs(t *testing.T) {
	// The values are all at least 256, because the runtime does not need to
	// allocate when it puts a smaller integer into an interface.
	tests := []proto.Message{
		&testpb.Scalars{
			A1: 1000, A2: 1000, A3: 1000, A4: 1000, A5: 1000, A6: 1000,
			A7: 1000, A8: 1000, A9: 1000, A10: 1000, A11: 1000, A12: 1000,
			B1: proto.Int32(1000), B2: proto.Int64(1000),
			B3: proto.Uint32(1000), B4: proto.Uint64(1000),
		},
		&testpb.Repeated{
			R1: []int32{1000, 1001, 1002},
			R2: []int64{1000, 1001, 1002},
			R3: []int32{1000, 1001, 1002},
			R4: []int64{1000, 1001, 1002},
			R5: []uint32{1000, 1001, 1002},
			R6: []uint64{1000, 1001, 1002},
		},
	}

	for _, test := range tests {
		md := test.ProtoReflect().Descriptor()
		t.Run(string(md.Name()), func(t *testing.T) {
			data, err := proto.Marshal(test)
			require.NoError(t, err)

			msg := hyperpb.NewMessage(hyperpb.CompileMessageDescriptor(md))
			require.NoError(t, msg.Unmarshal(data))
			require.True(t, proto.Equal(test, msg))

			fields := md.Fields()
			allocs := testing.AllocsPerRun(10, func() {
				for i := range fields.Len() {
					fd := fields.Get(i)
					if !fd.IsList() {
						sink = msg.Get(fd)
						continue
					}
					list := msg.Get(fd).List()
					for j := range list.Len() {
						sink = list.Get(j)
					}
				}
			})
			assert.Zero(t, allocs)
		})
	}
}
