package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/distance"
	"sort"
	"strings"
)

func (s *Store) FindSimilarFiles(
	x context.Context,
	query string,
	limit int,
) ([]string, error) {
	rows, e := s.database.QueryContext(
		x,
		"SELECT collection || '/' || path FROM document",
	)

	if e != nil {
		return nil, e
	}

	defer errors.LogClose(rows)
	lower := strings.ToLower(query)
	var candidates []string
	distances := map[string]int{}

	for rows.Next() {
		var path string

		if f := rows.Scan(&path); f != nil {
			return nil, f
		}

		d := distance.Levenshtein(strings.ToLower(path), lower)

		if d <= 5 {
			candidates = append(candidates, path)
			distances[path] = d
		}
	}

	if e := rows.Err(); e != nil {
		return nil, e
	}

	sort.Slice(
		candidates,
		func(i, j int) bool {
			return distances[candidates[i]] < distances[candidates[j]]
		},
	)

	if len(candidates) > limit {
		candidates = candidates[:limit]
	}

	return candidates, nil
}
