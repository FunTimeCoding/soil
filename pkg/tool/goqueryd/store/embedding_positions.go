package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) EmbeddingPositions(x context.Context) (map[string]map[int]int, error) {
	rows, e := s.database.QueryContext(
		x,
		`SELECT hash, sequence, position FROM embedding
		UNION ALL
		SELECT hash, sequence, position FROM embedding_failure`,
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	result := map[string]map[int]int{}

	for rows.Next() {
		var hash string
		var sequence, position int

		if f := rows.Scan(&hash, &sequence, &position); f != nil {
			return nil, f
		}

		if result[hash] == nil {
			result[hash] = map[int]int{}
		}

		result[hash][sequence] = position
	}

	return result, rows.Err()
}
