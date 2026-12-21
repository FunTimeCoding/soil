package sqlite_connection

import (
	"database/sql"
	"fmt"
	"github.com/funtimecoding/soil/pkg/relational/types/result"
)

func scanRows(rows *sql.Rows) (*result.Result, error) {
	columns, e := rows.Columns()

	if e != nil {
		return nil, fmt.Errorf("columns: %w", e)
	}

	values := [][]any{}

	for rows.Next() {
		v, f := scanRow(rows, len(columns))

		if f != nil {
			return nil, f
		}

		values = append(values, v)
	}

	if g := rows.Err(); g != nil {
		return nil, fmt.Errorf("rows: %w", g)
	}

	return result.New(columns, values), nil
}
