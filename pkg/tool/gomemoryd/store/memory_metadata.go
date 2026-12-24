package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) memoryMetadata(x context.Context, identifier int64) map[string]string {
	rows, e := s.database.QueryContext(
		x,
		`SELECT key, value FROM memory_metadata WHERE memory_identifier = ?`,
		identifier,
	)

	if e != nil {
		return nil
	}

	defer errors.LogClose(rows)
	var result map[string]string

	for rows.Next() {
		var key, value string

		if e := rows.Scan(&key, &value); e == nil {
			if result == nil {
				result = map[string]string{}
			}

			result[key] = value
		}
	}

	return result
}
