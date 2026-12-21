package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/record"
)

func (s *Store) PendingEmbeddings() []record.PendingDocument {
	rows, e := s.database.Query(
		`
		SELECT d.hash, c.body, MIN(d.path) AS path
		FROM document d
		JOIN content c ON d.hash = c.hash
		WHERE NOT EXISTS (SELECT 1 FROM embedding e WHERE e.hash = d.hash)
		AND NOT EXISTS (SELECT 1 FROM embedding_failure f WHERE f.hash = d.hash)
		GROUP BY d.hash
	`,
	)
	errors.Panic(e)
	defer errors.PanicClose(rows)
	var result []record.PendingDocument

	for rows.Next() {
		var p record.PendingDocument
		errors.Panic(rows.Scan(&p.Hash, &p.Body, &p.Path))
		result = append(result, p)
	}

	errors.Panic(rows.Err())

	return result
}
