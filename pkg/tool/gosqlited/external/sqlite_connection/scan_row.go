package sqlite_connection

import (
	"database/sql"
	"fmt"
)

func scanRow(
	rows *sql.Rows,
	width int,
) ([]any, error) {
	result := make([]any, width)
	pointers := make([]any, width)

	for i := range result {
		pointers[i] = &result[i]
	}

	if e := rows.Scan(pointers...); e != nil {
		return nil, fmt.Errorf("scan row: %w", e)
	}

	return result, nil
}
