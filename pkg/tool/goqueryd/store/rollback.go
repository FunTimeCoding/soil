package store

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
)

func rollback(t *sql.Tx) {
	if e := t.Rollback(); !errors.Is(e, sql.ErrTxDone) {
		errors.Log(e)
	}
}
