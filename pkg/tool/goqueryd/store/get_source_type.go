package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) GetSourceType(
	x context.Context,
	collection string,
	pathPrefix string,
) (string, error) {
	var sourceType string
	e := s.database.QueryRowContext(
		x,
		"SELECT source_type FROM source_type_tag WHERE collection = ? AND path_prefix = ?",
		collection,
		normalizePathPrefix(pathPrefix),
	).Scan(&sourceType)

	if errors.Is(e, sql.ErrNoRows) {
		return "", nil
	}

	return sourceType, e
}
