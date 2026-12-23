// Copyright 2019-present Facebook
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0

package gqlpage_test

import (
	"database/sql"
	"fmt"
	"slices"
	"testing"

	"entgo.io/contrib/entgql"
	"entgo.io/contrib/entgql/gqlpage"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

type walkItem struct {
	ID   int
	Name *string
	Rank *int
}

type (
	walkQuery  struct{ steps []func(*entsql.Selector) }
	walkOrder  = gqlpage.Order[walkItem, int]
	walkOption = gqlpage.Option[walkQuery, walkItem, int]
)

func walkColumn(column, structField string) *gqlpage.OrderField[walkItem, int] {
	return gqlpage.Column[walkItem, int](column, column, structField, func(opts ...entsql.OrderTermOption) func(*entsql.Selector) {
		return entsql.OrderByField(column, opts...).ToFunc()
	})
}

var (
	walkName = walkColumn("name", "Name")
	walkRank = walkColumn("rank", "Rank")
	walkOps  = &gqlpage.Ops[walkQuery, walkItem, int]{
		Where:      (*walkQuery).with,
		Order:      (*walkQuery).with,
		Fields:     func(*walkQuery) []string { return nil },
		ID:         func(item *walkItem) int { return item.ID },
		Default:    &walkOrder{Direction: entgql.OrderDirectionAsc, Field: walkColumn("id", "ID")},
		MultiOrder: true,
	}
)

func (q *walkQuery) with(step func(*entsql.Selector)) *walkQuery {
	return &walkQuery{steps: append(slices.Clone(q.steps), step)}
}

// clientCursor is the cursor as it comes back from a client: a null value decodes to an untyped nil.
func clientCursor(cursor entgql.Cursor[int]) *entgql.Cursor[int] {
	values := cursor.Value.([]any)
	for i, value := range values {
		switch value := value.(type) {
		case *string:
			if values[i] = nil; value != nil {
				values[i] = *value
			}
		case *int:
			if values[i] = nil; value != nil {
				values[i] = *value
			}
		}
	}
	return &cursor
}

func TestPager_WalkVisitsEveryRowOnceBothWays(t *testing.T) {
	t.Run("client cursor", func(t *testing.T) { testPagerWalk(t, clientCursor) })
	t.Run("in-memory cursor", func(t *testing.T) {
		testPagerWalk(t, func(cursor entgql.Cursor[int]) *entgql.Cursor[int] { return &cursor })
	})
}

func testPagerWalk(t *testing.T, received func(entgql.Cursor[int]) *entgql.Cursor[int]) {
	db, err := sql.Open("sqlite3", "file:pager_walk?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	_, err = db.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT, rank INTEGER);
		INSERT INTO items (id, name, rank) VALUES
			(1, 'b', 2), (2, NULL, 1), (3, 'a', NULL), (4, 'b', NULL), (5, NULL, NULL),
			(6, 'a', 1), (7, NULL, 3), (8, 'b', 1), (9, NULL, 1)`)
	require.NoError(t, err)
	const rowCount = 9

	readPage := func(t *testing.T, order []*walkOrder, after, before *entgql.Cursor[int], reverse bool, limit int) (ids []int, last *entgql.Cursor[int]) {
		pager, err := gqlpage.NewPager(walkOps, []walkOption{gqlpage.WithOrder[walkQuery](order)}, reverse)
		require.NoError(t, err)
		query, err := pager.ApplyCursors(&walkQuery{}, after, before)
		require.NoError(t, err)
		builder := entsql.Dialect(dialect.SQLite)
		selector := builder.Select("id", "name", "rank").From(builder.Table("items")).Limit(limit)
		for _, step := range pager.ApplyOrder(query).steps {
			step(selector)
		}
		text, args := selector.Query()
		rows, err := db.Query(text, args...)
		require.NoError(t, err, text)
		defer rows.Close()
		for rows.Next() {
			item := &walkItem{}
			require.NoError(t, rows.Scan(&item.ID, &item.Name, &item.Rank))
			ids = append(ids, item.ID)
			last = received(pager.ToCursor(item))
		}
		require.NoError(t, rows.Err())
		return ids, last
	}
	walk := func(t *testing.T, order []*walkOrder, reverse bool, pageSize int) (visited []int) {
		var cursor *entgql.Cursor[int]
		for len(visited) <= rowCount {
			after, before := cursor, (*entgql.Cursor[int])(nil)
			if reverse {
				after, before = nil, cursor
			}
			ids, last := readPage(t, order, after, before, reverse, pageSize)
			visited = append(visited, ids...)
			if len(ids) < pageSize {
				break
			}
			cursor = last
		}
		return visited
	}
	check := func(name string, order ...*walkOrder) {
		t.Run(name, func(t *testing.T) {
			want, _ := readPage(t, order, nil, nil, false, rowCount+1)
			require.Len(t, want, rowCount)
			for pageSize := 1; pageSize <= 3; pageSize++ {
				require.Equal(t, want, walk(t, order, false, pageSize), "forward, page size %d", pageSize)
				backward := walk(t, order, true, pageSize)
				slices.Reverse(backward)
				require.Equal(t, want, backward, "backward, page size %d", pageSize)
			}
		})
	}

	check("no order")
	check("explicit default order", walkOps.Default)
	check("name, then explicit default order", &walkOrder{Direction: entgql.OrderDirectionAsc, Field: walkName}, walkOps.Default)
	directions := []entgql.OrderDirection{entgql.OrderDirectionAsc, entgql.OrderDirectionDesc}
	nullsDirections := []entgql.NullsDirection{"", entgql.NullsFirst, entgql.NullsLast}
	for _, nameDirection := range directions {
		for _, nameNulls := range nullsDirections {
			byName := &walkOrder{Direction: nameDirection, Field: walkName, NullsDirection: nameNulls}
			name := fmt.Sprintf("name %s nulls %q", nameDirection, nameNulls)
			check(name, byName)
			for _, rankDirection := range directions {
				for _, rankNulls := range nullsDirections {
					check(fmt.Sprintf("%s, rank %s nulls %q", name, rankDirection, rankNulls),
						byName, &walkOrder{Direction: rankDirection, Field: walkRank, NullsDirection: rankNulls})
				}
			}
		}
	}
}
