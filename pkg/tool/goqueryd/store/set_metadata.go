package store

import (
	"context"
	"database/sql"
)

func (s *Store) SetMetadata(
	x context.Context,
	collection string,
	path string,
	metadata map[string][]string,
) error {
	return s.transact(
		x,
		func(t *sql.Tx) error {
			return writeMetadata(x, t, collection, path, metadata)
		},
	)
}
