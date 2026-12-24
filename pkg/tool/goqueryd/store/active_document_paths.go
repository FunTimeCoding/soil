package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) activeDocumentPaths(x context.Context, collection string) ([]string, error) {
	rows, e := s.database.QueryContext(
		x,
		"SELECT path FROM document WHERE collection = ?",
		collection,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []string

	for rows.Next() {
		var path string

		if f := rows.Scan(&path); f != nil {
			return nil, f
		}

		result = append(result, path)
	}

	return result, rows.Err()
}
