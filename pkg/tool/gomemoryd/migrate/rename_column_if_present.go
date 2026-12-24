package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func renameColumnIfPresent(
	x context.Context,
	d *sql.DB,
	table string,
	from string,
	to string,
) {
	if !hasColumn(x, d, table, from) || hasColumn(x, d, table, to) {
		return
	}

	_, e := d.ExecContext(
		x,
		fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", table, from, to),
	)
	errors.Panic(e)
}
