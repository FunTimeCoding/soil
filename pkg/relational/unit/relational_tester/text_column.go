package relational_tester

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
)

func TextColumn(
	d *sql.DB,
	query string,
	v ...any,
) []string {
	r, e := d.Query(query, v...)
	errors.Panic(e)
	defer errors.PanicClose(r)
	var result []string

	for r.Next() {
		var s string
		errors.Panic(r.Scan(&s))
		result = append(result, s)
	}

	errors.Panic(r.Err())

	return result
}
