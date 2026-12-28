// Copyright 2019-present Facebook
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

package entgql_test

import (
	"io"
	"testing"

	"entgo.io/contrib/entgql"
	"github.com/stretchr/testify/require"
)

type valueID string

func (id valueID) MarshalGQL(w io.Writer) { _, _ = io.WriteString(w, "v:"+string(id)) }

type pointerID struct{ s string }

func (id *pointerID) MarshalGQL(w io.Writer) { _, _ = io.WriteString(w, "p:"+id.s) }

func TestMarshalID(t *testing.T) {
	byValue := &struct{ ID valueID }{"1"}
	require.Equal(t, "v:1", entgql.MarshalID(byValue.ID.MarshalGQL))
	pointerReceiver := &struct{ ID pointerID }{pointerID{"2"}}
	require.Equal(t, "p:2", entgql.MarshalID(pointerReceiver.ID.MarshalGQL))
	pointerType := &struct{ ID *pointerID }{&pointerID{"3"}}
	require.Equal(t, "p:3", entgql.MarshalID(pointerType.ID.MarshalGQL))
}
