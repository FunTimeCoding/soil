package store

import (
	"context"
	"database/sql"
)

func (s *Store) DeleteEmbeddings(x context.Context, hash string) error {
	return s.transact(
		x,
		func(t *sql.Tx) error {
			if _, e := t.ExecContext(
				x,
				"DELETE FROM embedding WHERE hash = ?",
				hash,
			); e != nil {
				return e
			}

			_, f := t.ExecContext(
				x,
				"DELETE FROM embedding_failure WHERE hash = ?",
				hash,
			)

			return f
		},
	)
}
