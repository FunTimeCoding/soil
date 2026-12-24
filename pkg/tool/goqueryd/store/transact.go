package store

import (
	"context"
	"database/sql"
)

func (s *Store) transact(x context.Context, write func(t *sql.Tx) error) error {
	t, e := s.database.BeginTx(x, nil)

	if e != nil {
		return e
	}

	defer rollback(t)

	if f := write(t); f != nil {
		return f
	}

	return t.Commit()
}
