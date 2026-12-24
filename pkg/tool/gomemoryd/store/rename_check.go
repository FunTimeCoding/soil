package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
)

func renameCheck(
	x context.Context,
	t *sql.Tx,
	identifier int64,
	scope string,
	name string,
) error {
	var count int
	e := t.QueryRowContext(
		x,
		`SELECT COUNT(*) FROM memory
		WHERE scope = ? AND name = ? AND is_active = 1 AND identifier != ?`,
		scope,
		name,
		identifier,
	).Scan(&count)

	if e != nil {
		return e
	}

	if count > 0 {
		return conflict.Format(
			"memory name already exists in its scope: %s",
			name,
		)
	}

	return nil
}
