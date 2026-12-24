package store

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) documentsMetadata(
	x context.Context,
	identifiers []int,
) (map[int]map[string][]string, error) {
	if len(identifiers) == 0 {
		return nil, nil
	}

	rows, e := s.database.QueryContext(
		x,
		fmt.Sprintf(
			`SELECT document_identifier, key, value
			FROM document_metadata
			WHERE document_identifier IN (%s)`,
			placeholders(len(identifiers)),
		),
		integerArguments(identifiers)...,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	result := map[int]map[string][]string{}

	for rows.Next() {
		var identifier int
		var key, value string

		if f := rows.Scan(&identifier, &key, &value); f != nil {
			return nil, f
		}

		if result[identifier] == nil {
			result[identifier] = map[string][]string{}
		}

		result[identifier][key] = append(result[identifier][key], value)
	}

	if g := rows.Err(); g != nil {
		return nil, g
	}

	return result, nil
}
