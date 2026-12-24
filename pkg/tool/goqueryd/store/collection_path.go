package store

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
)

func (s *Store) collectionPath(x context.Context, name string) (string, string, error) {
	var path, pattern string
	e := s.database.QueryRowContext(
		x,
		"SELECT path, pattern FROM collection WHERE name = ?",
		name,
	).Scan(&path, &pattern)

	if errors.Is(e, sql.ErrNoRows) {
		return "", "", not_found.New(constant.CollectionKind, name)
	}

	return path, pattern, e
}
