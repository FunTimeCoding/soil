package store

import (
	"context"
	"database/sql"
)

func dropContent(
	x context.Context,
	t *sql.Tx,
	hash string,
) error {
	var references int

	if e := t.QueryRowContext(
		x,
		"SELECT COUNT(*) FROM document WHERE hash = ?",
		hash,
	).Scan(&references); e != nil || references > 0 {
		return e
	}

	for _, statement := range []string{
		"DELETE FROM embedding WHERE hash = ?",
		"DELETE FROM embedding_failure WHERE hash = ?",
		"DELETE FROM content WHERE hash = ?",
	} {
		if _, f := t.ExecContext(x, statement, hash); f != nil {
			return f
		}
	}

	return nil
}
