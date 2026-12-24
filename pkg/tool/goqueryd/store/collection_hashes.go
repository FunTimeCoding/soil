package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
)

func collectionHashes(
	x context.Context,
	t *sql.Tx,
	name string,
) ([]string, error) {
	rows, e := t.QueryContext(
		x,
		"SELECT DISTINCT hash FROM document WHERE collection = ?",
		name,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []string

	for rows.Next() {
		var hash string

		if f := rows.Scan(&hash); f != nil {
			return nil, f
		}

		result = append(result, hash)
	}

	return result, rows.Err()
}
