package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/result"
)

func (s *Store) ListContexts(x context.Context) ([]result.ContextEntry, error) {
	rows, e := s.database.QueryContext(
		x,
		"SELECT collection, path_prefix, description FROM context ORDER BY collection, path_prefix",
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var r []result.ContextEntry

	for rows.Next() {
		var c result.ContextEntry

		if f := rows.Scan(&c.Collection, &c.PathPrefix, &c.Description); f != nil {
			return nil, f
		}

		r = append(r, c)
	}

	if g := rows.Err(); g != nil {
		return nil, g
	}

	return r, nil
}
