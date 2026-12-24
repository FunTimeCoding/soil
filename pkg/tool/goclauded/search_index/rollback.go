package search_index

import (
	"database/sql"
	"errors"
	soilErrors "github.com/funtimecoding/soil/pkg/errors"
)

func rollback(t *sql.Tx) {
	if e := t.Rollback(); e != nil && !errors.Is(e, sql.ErrTxDone) {
		soilErrors.Log(e)
	}
}
