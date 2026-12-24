package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func hasColumn(
	x context.Context,
	d *sql.DB,
	table string,
	column string,
) bool {
	rows, e := d.QueryContext(x, fmt.Sprintf("PRAGMA table_info(%s)", table))

	if e != nil {
		return false
	}

	defer errors.PanicClose(rows)

	for rows.Next() {
		var cid int
		var name, columnType string
		var notNull int
		var defaultValue *string
		var pk int

		if rows.Scan(
			&cid,
			&name,
			&columnType,
			&notNull,
			&defaultValue,
			&pk,
		) != nil {
			return false
		}

		if name == column {
			return true
		}
	}

	return false
}
