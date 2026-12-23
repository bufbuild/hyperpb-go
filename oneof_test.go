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

	"github.com/protocolbuffers/protoscope"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"

	"buf.build/go/hyperpb"
)

// TestOneofMemberSwitch checks that setting a message or group member of a
// oneof does not reuse the storage of a different member.
func TestOneofMemberSwitch(t *testing.T) {
	t.Parallel()

	file := new(descriptorpb.FileDescriptorProto)
	require.NoError(t, prototext.Unmarshal([]byte(`
		name: "oneof_member_switch.proto"
		syntax: "proto2"
		message_type {
			name: "M"
			oneof_decl { name: "o" }
			field { name: "int" number: 1 label: LABEL_OPTIONAL type: TYPE_FIXED64 oneof_index: 0 }
			field { name: "str" number: 2 label: LABEL_OPTIONAL type: TYPE_STRING oneof_index: 0 }
			field { name: "a" number: 3 label: LABEL_OPTIONAL type: TYPE_MESSAGE type_name: ".A" oneof_index: 0 }
			field { name: "b" number: 4 label: LABEL_OPTIONAL type: TYPE_MESSAGE type_name: ".B" oneof_index: 0 }
			field { name: "g" number: 5 label: LABEL_OPTIONAL type: TYPE_GROUP type_name: ".M.G" oneof_index: 0 }
			nested_type {
				name: "G"
				field { name: "x" number: 1 label: LABEL_OPTIONAL type: TYPE_INT32 }
				field { name: "y" number: 2 label: LABEL_OPTIONAL type: TYPE_INT32 }
			}
		}
		message_type {
			name: "A"
			field { name: "x" number: 1 label: LABEL_OPTIONAL type: TYPE_INT32 }
			field { name: "y" number: 2 label: LABEL_OPTIONAL type: TYPE_INT32 }
		}
		message_type {
			name: "B"
			field { name: "s" number: 1 label: LABEL_REPEATED type: TYPE_STRING }
		}
	`), file))
	fd, err := protodesc.NewFile(file, protoregistry.GlobalFiles)
	require.NoError(t, err)
	md := fd.Messages().ByName("M")
	ty := hyperpb.CompileMessageDescriptor(md)

	members := []struct{ name, first, second string }{
		{"int", `1: 0x1122334411223344i64`, `1: 1i64`},
		{"str", `2: {"hello"}`, `2: {"world"}`},
		{"a", `3: {1: 1}`, `3: {2: 2}`},
		{"b", `4: {1: {"x"}}`, `4: {1: {"y"}}`},
		{"b-empty", `4: {}`, `4: {}`},
		{"g", `5: !{1: 1}`, `5: !{2: 2}`},
	}

	// Every pair of members, including a member with itself, which must merge,
	// followed by the first one again.
	for _, a := range members {
		for _, b := range members {
			t.Run(a.name+"/"+b.name, func(t *testing.T) {
				t.Parallel()

				for _, text := range []string{
					a.first + "\n" + b.second,
					a.first + "\n" + b.second + "\n" + a.second,
				} {
					data, err := protoscope.NewScanner(text).Exec()
					require.NoError(t, err)

					want := dynamicpb.NewMessage(md)
					require.NoError(t, proto.Unmarshal(data, want))

					got := hyperpb.NewMessage(ty)
					require.NoError(t, got.Unmarshal(data))
					require.True(t, proto.Equal(want, got), "%s\nwant: %v\ngot:  %v", text, want, got)
				}
			})
		}
	}
}
