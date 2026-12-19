package store

import (
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func hasColumn(
	d *sql.DB,
	table string,
	column string,
) bool {
	rows, e := d.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))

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
