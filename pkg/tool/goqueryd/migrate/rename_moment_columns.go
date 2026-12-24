package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
)

func renameMomentColumns(
	x context.Context,
	d *sql.DB,
) {
	for _, r := range [][3]string{
		{"content", "created_at", "create_time"},
		{"document", "created_at", "create_time"},
		{"document", "modified_at", "modify_time"},
	} {
		var name string

		if d.QueryRowContext(
			x,
			`SELECT name FROM pragma_table_info(?) WHERE name = ?`,
			r[0],
			r[1],
		).Scan(&name) != nil {
			continue
		}

		_, e := d.ExecContext(
			x,
			fmt.Sprintf(
				"ALTER TABLE %s RENAME COLUMN %s TO %s",
				r[0],
				r[1],
				r[2],
			),
		)
		errors.Panic(e)
	}
}
