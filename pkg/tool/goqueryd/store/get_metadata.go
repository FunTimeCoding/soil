package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) GetMetadata(x context.Context, documentIdentifier int) (map[string][]string, error) {
	rows, e := s.database.QueryContext(
		x,
		"SELECT key, value FROM document_metadata WHERE document_identifier = ?",
		documentIdentifier,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	result := map[string][]string{}

	for rows.Next() {
		var key, value string

		if f := rows.Scan(&key, &value); f != nil {
			return nil, f
		}

		result[key] = append(result[key], value)
	}

	if g := rows.Err(); g != nil {
		return nil, g
	}

	if len(result) == 0 {
		return nil, nil
	}

	return result, nil
}
