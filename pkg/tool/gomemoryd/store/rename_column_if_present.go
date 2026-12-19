package store

import (
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func renameColumnIfPresent(
	d *sql.DB,
	table string,
	from string,
	to string,
) {
	if !hasColumn(d, table, from) || hasColumn(d, table, to) {
		return
	}

	_, e := d.Exec(
		fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", table, from, to),
	)
	errors.PanicOnError(e)
}
