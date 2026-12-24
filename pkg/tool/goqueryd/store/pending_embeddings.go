package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (s *Store) PendingEmbeddings(x context.Context) ([]record.PendingDocument, error) {
	rows, e := s.database.QueryContext(
		x,
		`
		SELECT d.hash, c.body, MIN(d.path) AS path
		FROM document d
		JOIN content c ON d.hash = c.hash
		WHERE NOT EXISTS (SELECT 1 FROM embedding e WHERE e.hash = d.hash)
		AND NOT EXISTS (SELECT 1 FROM embedding_failure f WHERE f.hash = d.hash)
		GROUP BY d.hash
	`,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	var result []record.PendingDocument

	for rows.Next() {
		var p record.PendingDocument

		if f := rows.Scan(&p.Hash, &p.Body, &p.Path); f != nil {
			return nil, f
		}

		result = append(result, p)
	}

	if g := rows.Err(); g != nil {
		return nil, g
	}

	return result, nil
}
