package search_index

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (i *Index) Sessions(x context.Context) ([]string, error) {
	rows, e := i.database.QueryContext(x, "SELECT session FROM harbor_file")

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []string

	for rows.Next() {
		var session string

		if f := rows.Scan(&session); f != nil {
			return nil, f
		}

		result = append(result, session)
	}

	return result, rows.Err()
}
