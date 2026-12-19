package store

import (
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func addColumnIfMissing(
	d *sql.DB,
	table string,
	column string,
	definition string,
) {
	if hasColumn(d, table, column) {
		return
	}

	_, e := d.Exec(
		fmt.Sprintf(
			"ALTER TABLE %s ADD COLUMN %s %s",
			table,
			column,
			definition,
		),
	)
	errors.PanicOnError(e)
}
