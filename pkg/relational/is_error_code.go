package relational

import (
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
)

func IsErrorCode(
	e error,
	code string,
) bool {
	if f, okay := errors.AsType[*pgconn.PgError](e); okay {
		return f.Code == code
	}

	return false
}
