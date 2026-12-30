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

package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Lead struct{ ent.Schema }

func (Lead) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("contact", Contact.Type).Unique().
			Annotations(entgql.OrderField("CONTACT_RECORD_TYPE_NAME")),
	}
}

func (Lead) Annotations() []schema.Annotation {
	return []schema.Annotation{entgql.RelayConnection(), entgql.MultiOrder()}
}

type Contact struct{ ent.Schema }

func (Contact) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("record_type", RecordType.Type).Unique().
			Annotations(entgql.OrderField("RECORD_TYPE_NAME")),
	}
}

type RecordType struct{ ent.Schema }

func (RecordType) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").Annotations(entgql.OrderField("NAME")),
	}
}
