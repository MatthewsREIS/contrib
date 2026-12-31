package entgql_test

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"entgo.io/contrib/entgql"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

func TestMultiCursorsPredicateNullsLastVisitsEveryRow(t *testing.T) {
	db, err := sql.Open("sqlite3", "file:multi_cursor_nulls?mode=memory&cache=shared")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	_, err = db.Exec(`CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT);
		INSERT INTO items (id, name) VALUES (1, 'b'), (2, NULL), (3, 'a'), (4, 'b'), (5, NULL), (6, 'a'), (7, NULL)`)
	require.NoError(t, err)

	readPage := func(t *testing.T, direction entgql.OrderDirection, after *entgql.Cursor[int], pageSize int) []*entgql.Cursor[int] {
		builder := entsql.Dialect(dialect.SQLite)
		query := builder.Select("id", "name").From(builder.Table("items")).
			OrderExpr(entsql.Expr("name "+string(direction)+" NULLS LAST"), entsql.Expr("id")).
			Limit(pageSize)
		predicates, err := entgql.MultiCursorsPredicate(after, nil, &entgql.MultiCursorsOptions{
			FieldID:         "id",
			DirectionID:     entgql.OrderDirectionAsc,
			Fields:          []string{"name"},
			Directions:      []entgql.OrderDirection{direction},
			NullsDirections: []entgql.NullsDirection{entgql.NullsLast},
		})
		require.NoError(t, err)
		for _, predicate := range predicates {
			predicate(query)
		}
		text, args := query.Query()
		rows, err := db.Query(text, args...)
		require.NoError(t, err)
		defer rows.Close()
		var page []*entgql.Cursor[int]
		for rows.Next() {
			var (
				id   int
				name sql.NullString
			)
			require.NoError(t, rows.Scan(&id, &name))
			var value any
			if name.Valid {
				value = name.String
			}
			page = append(page, &entgql.Cursor[int]{ID: id, Value: []any{value}})
		}
		require.NoError(t, rows.Err())
		return page
	}

	for direction, want := range map[entgql.OrderDirection][]int{
		entgql.OrderDirectionAsc:  {3, 6, 1, 4, 2, 5, 7},
		entgql.OrderDirectionDesc: {1, 4, 3, 6, 2, 5, 7},
	} {
		for pageSize := 1; pageSize <= 3; pageSize++ {
			t.Run(fmt.Sprintf("%s/page size %d", direction, pageSize), func(t *testing.T) {
				var (
					got   []int
					after *entgql.Cursor[int]
				)
				for len(got) <= len(want) {
					page := readPage(t, direction, after, pageSize)
					for _, row := range page {
						got = append(got, row.ID)
						after = row
					}
					if len(page) < pageSize {
						break
					}
				}
				require.Equal(t, want, got)
			})
		}
	}
}

func TestMultiCursorsPredicateIDHasNoNullCheck(t *testing.T) {
	where := func(t *testing.T, cursor *entgql.Cursor[int], fields ...string) string {
		builder := entsql.Dialect(dialect.Postgres)
		query := builder.Select("id").From(builder.Table("items")).Where(entsql.EQ("tenant", 1))
		directions := make([]entgql.OrderDirection, len(fields))
		for i := range directions {
			directions[i] = entgql.OrderDirectionAsc
		}
		predicates, err := entgql.MultiCursorsPredicate(cursor, nil, &entgql.MultiCursorsOptions{
			FieldID:     "id",
			DirectionID: entgql.OrderDirectionAsc,
			Fields:      fields,
			Directions:  directions,
		})
		require.NoError(t, err)
		for _, predicate := range predicates {
			predicate(query)
		}
		text, _ := query.Query()
		_, condition, _ := strings.Cut(text, " WHERE ")
		return condition
	}
	require.Equal(t, `"tenant" = $1 AND "items"."id" > $2`,
		where(t, &entgql.Cursor[int]{ID: 7, Value: []any{7}}, "id"))
	require.Equal(t, `"tenant" = $1 AND ("items"."name" > $2 OR "items"."name" IS NULL OR ("items"."name" = $3 AND "items"."id" > $4))`,
		where(t, &entgql.Cursor[int]{ID: 7, Value: []any{"a"}}, "name"))
}
