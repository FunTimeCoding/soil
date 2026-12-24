package store

import (
	"context"
	"database/sql"
)

type executor interface {
	ExecContext(
		x context.Context,
		query string,
		arguments ...any,
	) (sql.Result, error)
	QueryRowContext(
		x context.Context,
		query string,
		arguments ...any,
	) *sql.Row
}
