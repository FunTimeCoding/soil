package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (s *Store) ResolveContext(
	x context.Context,
	collection string,
	filePath string,
) (string, error) {
	normalized := join.Empty(stringsConstant.Slash, filePath)
	prefixes := pathPrefixes(normalized)
	rows, e := s.database.QueryContext(
		x,
		`SELECT path_prefix, description FROM context
		WHERE collection = ? ORDER BY length(path_prefix)`,
		collection,
	)

	if e != nil {
		return "", e
	}

	defer errors.LogClose(rows)
	var descriptions []string

	for rows.Next() {
		var prefix, description string

		if f := rows.Scan(&prefix, &description); f != nil {
			return "", f
		}

		if prefixes[prefix] {
			descriptions = append(descriptions, description)
		}
	}

	if g := rows.Err(); g != nil {
		return "", g
	}

	return strings.Join(descriptions, "\n\n"), nil
}
