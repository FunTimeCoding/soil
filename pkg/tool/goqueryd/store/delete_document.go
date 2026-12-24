package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) DeleteDocument(
	x context.Context,
	collection string,
	path string,
) (bool, error) {
	deleted := false
	e := s.transact(
		x,
		func(t *sql.Tx) error {
			var hash string
			f := t.QueryRowContext(
				x,
				"SELECT hash FROM document WHERE collection = ? AND path = ?",
				collection,
				path,
			).Scan(&hash)

			if errors.Is(f, sql.ErrNoRows) {
				return nil
			}

			if f != nil {
				return f
			}

			if _, g := t.ExecContext(
				x,
				"DELETE FROM document WHERE collection = ? AND path = ?",
				collection,
				path,
			); g != nil {
				return g
			}

			deleted = true

			return dropContent(x, t, hash)
		},
	)

	if e != nil {
		return false, e
	}

	return deleted, nil
}
