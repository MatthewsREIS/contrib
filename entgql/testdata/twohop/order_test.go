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

package twohop

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"entgo.io/contrib/entgql"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqlgraph"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"

	"twohop/ent"
)

func seededClient(t *testing.T) *ent.Client {
	db, err := sql.Open(dialect.SQLite, "file:"+t.Name()+"?mode=memory&cache=shared&_fk=1")
	require.NoError(t, err)
	client := ent.NewClient(ent.Driver(db))
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	require.NoError(t, client.Schema.Create(context.Background()))
	// IDs differ between tables, so a join on the wrong column changes the order.
	_, err = db.DB().Exec(`
		INSERT INTO record_types (id, name) VALUES (31, 'Buyer'), (32, 'Agent'), (33, 'Owner');
		INSERT INTO contacts (id, contact_record_type) VALUES (21, 33), (22, 31), (23, 32), (24, NULL);
		INSERT INTO leads (id, lead_contact) VALUES (1, 21), (2, NULL), (3, 22), (4, 24), (5, 23), (6, 22)`)
	require.NoError(t, err)
	return client
}

func clientCursor(t *testing.T, cursor *ent.Cursor) *ent.Cursor {
	var encoded strings.Builder
	cursor.MarshalGQL(&encoded)
	raw, err := strconv.Unquote(encoded.String())
	require.NoError(t, err)
	decoded := new(ent.Cursor)
	require.NoError(t, decoded.UnmarshalGQL(raw))
	return decoded
}

func forward(t *testing.T, client *ent.Client, direction entgql.OrderDirection, size int) (ids []int) {
	var after *ent.Cursor
	for range 10 {
		page, err := ent.LeadQueryPaginate(client.Lead.Query(), context.Background(), after, &size, nil, nil, byRecordTypeName(direction))
		require.NoError(t, err)
		for _, edge := range page.Edges {
			ids = append(ids, edge.Node.ID)
		}
		if !page.PageInfo.HasNextPage {
			break
		}
		after = clientCursor(t, page.PageInfo.EndCursor)
	}
	return ids
}

func backward(t *testing.T, client *ent.Client, direction entgql.OrderDirection, size int) (ids []int) {
	var before *ent.Cursor
	for range 10 {
		page, err := ent.LeadQueryPaginate(client.Lead.Query(), context.Background(), nil, nil, before, &size, byRecordTypeName(direction))
		require.NoError(t, err)
		var pageIDs []int
		for _, edge := range page.Edges {
			pageIDs = append(pageIDs, edge.Node.ID)
		}
		ids = append(pageIDs, ids...)
		if !page.PageInfo.HasPreviousPage {
			break
		}
		before = clientCursor(t, page.PageInfo.StartCursor)
	}
	return ids
}

func byRecordTypeName(direction entgql.OrderDirection) ent.LeadPaginateOption {
	return ent.WithLeadOrder([]*ent.LeadOrder{{Field: ent.LeadOrderFieldContactRecordTypeName, Direction: direction}})
}

func TestOrderAndPaging(t *testing.T) {
	client := seededClient(t)
	for direction, want := range map[entgql.OrderDirection][]int{
		entgql.OrderDirectionAsc:  {5, 3, 6, 1, 2, 4},
		entgql.OrderDirectionDesc: {1, 3, 6, 5, 2, 4},
	} {
		for _, size := range []int{1, 2, len(want)} {
			require.Equal(t, want, forward(t, client, direction, size), "%s forward, page size %d", direction, size)
			require.Equal(t, want, backward(t, client, direction, size), "%s backward, page size %d", direction, size)
		}
	}
}

func TestOrderIgnoresRowsHiddenByScope(t *testing.T) {
	client := seededClient(t)
	sqlgraph.SetNeighborScope(func(_ context.Context, table string) func(*sql.Selector) {
		if table != "record_types" {
			return nil
		}
		return func(s *sql.Selector) { s.Where(sql.NEQ(s.C("name"), "Agent")) }
	})
	t.Cleanup(func() { sqlgraph.SetNeighborScope(nil) })
	require.Equal(t, []int{3, 6, 1, 2, 4, 5}, forward(t, client, entgql.OrderDirectionAsc, 2))
}
