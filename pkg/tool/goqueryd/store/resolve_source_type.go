package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) ResolveSourceType(
	x context.Context,
	collection string,
	documentPath string,
) (string, error) {
	for _, prefix := range sourceTypePrefixes(documentPath) {
		var sourceType string
		e := s.database.QueryRowContext(
			x,
			`SELECT source_type FROM source_type_tag
			WHERE (collection = ? OR collection = '') AND path_prefix = ?
			ORDER BY CASE WHEN collection = ? THEN 0 ELSE 1 END
			LIMIT 1`,
			collection,
			prefix,
			collection,
		).Scan(&sourceType)

		if e == nil {
			return sourceType, nil
		}

		if !errors.Is(e, sql.ErrNoRows) {
			return "", e
		}
	}

	return "", nil
}
