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

package todo

import (
	"context"
	"fmt"
	"testing"

	"entgo.io/contrib/entgql/fixtures/todogotype/ent/enttest"
	"entgo.io/contrib/entgql/fixtures/todogotype/ent/todo"

	"entgo.io/ent/dialect"
	"github.com/99designs/gqlgen/client"
	"github.com/99designs/gqlgen/graphql/handler"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

func TestSanity(t *testing.T) {
	ctx := context.Background()
	ec := enttest.Open(
		t, dialect.SQLite,
		fmt.Sprintf("file:%s?mode=memory&cache=shared&_fk=1", t.Name()),
	)
	srv := handler.NewDefaultServer(NewSchema(ec))
	gqlc := client.New(srv)

	todos := ec.Todo.CreateBulk(
		ec.Todo.Create().With(todo.Field.ID.Set("todos/1"), todo.Field.Text.Set("1"), todo.Field.Status.Set(todo.StatusInProgress)),
		ec.Todo.Create().With(todo.Field.ID.Set("todos/2"), todo.Edge.Parent.SetID("todos/1"), todo.Field.Text.Set("2"), todo.Field.Status.Set(todo.StatusInProgress)),
		ec.Todo.Create().With(todo.Field.ID.Set("todos/3"), todo.Field.Text.Set("3"), todo.Field.Status.Set(todo.StatusInProgress)),
	).SaveX(ctx)

	for i := range todos {
		var rsp struct {
			Node struct {
				Text string
			}
		}
		err := gqlc.Post(`query node($id: ID!) {
	    	node(id: $id) {
	    		... on Todo {
					text
				}
			}
		}`, &rsp, client.Var("id", todos[i].ID))
		require.NoError(t, err)
		require.Equal(t, todos[i].Text, rsp.Node.Text)
	}

	var rsp struct {
		Node struct {
			Parent   struct{ Text string }
			Children struct {
				Edges []struct{ Node struct{ Text string } }
			}
		}
	}
	const edges = `query node($id: ID!) {
		node(id: $id) {
			... on Todo {
				parent { text }
				children { edges { node { text } } }
			}
		}
	}`
	require.NoError(t, gqlc.Post(edges, &rsp, client.Var("id", "todos/2")))
	require.Equal(t, "1", rsp.Node.Parent.Text)
	require.NoError(t, gqlc.Post(edges, &rsp, client.Var("id", "todos/1")))
	require.Len(t, rsp.Node.Children.Edges, 1)
	require.Equal(t, "2", rsp.Node.Children.Edges[0].Node.Text)
}
