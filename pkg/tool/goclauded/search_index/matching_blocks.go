package search_index

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"strings"
)

func (i *Index) MatchingBlocks(
	x context.Context,
	session string,
	query string,
	kinds []string,
) (map[string]bool, error) {
	result := map[string]bool{}
	kinds = kindsOrDefault(kinds)

	for term := range strings.FieldsSeq(query) {
		condition, argument := termCondition(term)
		arguments := []any{argument, session}

		for _, kind := range kinds {
			arguments = append(arguments, kind)
		}

		rows, e := i.database.QueryContext(
			x,
			fmt.Sprintf(
				`SELECT b.identifier
				FROM block_text JOIN block b ON b.rowid = block_text.rowid
				WHERE %s AND b.session = ? AND b.kind IN (%s)`,
				condition,
				placeholders(len(kinds)),
			),
			arguments...,
		)

		if e != nil {
			return nil, e
		}

		for rows.Next() {
			var identifier string

			if f := rows.Scan(&identifier); f != nil {
				errors.LogClose(rows)

				return nil, f
			}

			result[identifier] = true
		}

		errors.LogClose(rows)

		if f := rows.Err(); f != nil {
			return nil, f
		}
	}

	return result, nil
}
