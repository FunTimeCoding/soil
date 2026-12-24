package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func addColumnIfMissing(
	x context.Context,
	d *sql.DB,
	table string,
	column string,
	definition string,
) {
	if hasColumn(x, d, table, column) {
		return
	}

	_, e := d.ExecContext(
		x,
		fmt.Sprintf(
			"ALTER TABLE %s ADD COLUMN %s %s",
			table,
			column,
			definition,
		),
	)
	errors.Panic(e)
}
