package store

import (
	"context"
	"database/sql"
)

func (s *Store) DeleteCollection(x context.Context, name string) (bool, error) {
	deleted := false
	e := s.transact(
		x,
		func(t *sql.Tx) error {
			var exists int

			if f := t.QueryRowContext(
				x,
				"SELECT COUNT(*) FROM collection WHERE name = ?",
				name,
			).Scan(&exists); f != nil || exists == 0 {
				return f
			}

			hashes, g := collectionHashes(x, t, name)

			if g != nil {
				return g
			}

			if _, h := t.ExecContext(
				x,
				"DELETE FROM document WHERE collection = ?",
				name,
			); h != nil {
				return h
			}

			for _, hash := range hashes {
				if i := dropContent(x, t, hash); i != nil {
					return i
				}
			}

			for _, statement := range []string{
				"DELETE FROM context WHERE collection = ?",
				"DELETE FROM source_type_tag WHERE collection = ?",
				"DELETE FROM collection WHERE name = ?",
			} {
				if _, j := t.ExecContext(x, statement, name); j != nil {
					return j
				}
			}

			deleted = true

			return nil
		},
	)

	if e != nil {
		return false, e
	}

	return deleted, nil
}
