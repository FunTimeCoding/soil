package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (s *Store) documentIdentifiers(x context.Context, keys []record.DocumentKey) (map[record.DocumentKey]int, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	var arguments []any

	for _, k := range keys {
		arguments = append(arguments, k.Collection, k.Path)
	}

	rows, e := s.database.QueryContext(
		x,
		fmt.Sprintf(
			`SELECT collection, path, identifier
			FROM document
			WHERE %s`,
			orPairs(len(keys)),
		),
		arguments...,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	result := map[record.DocumentKey]int{}

	for rows.Next() {
		var collection, path string
		var identifier int

		if f := rows.Scan(&collection, &path, &identifier); f != nil {
			return nil, f
		}

		result[record.DocumentKey{
			Collection: collection,
			Path:       path,
		}] = identifier
	}

	if g := rows.Err(); g != nil {
		return nil, g
	}

	return result, nil
}
