package relational

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/jackc/pgx/v5"
)

func (d *Database) Commit(t pgx.Tx) {
	errors.Panic(t.Commit(d.context))
}
