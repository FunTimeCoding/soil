package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/constant"
)

func (s *Store) AddCollection(
	x context.Context,
	name string,
	path string,
	pattern string,
) error {
	if pattern == "" {
		pattern = constant.DefaultGlob
	}

	_, e := s.database.ExecContext(
		x,
		`INSERT INTO collection (name, path, pattern) VALUES (?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET path = excluded.path, pattern = excluded.pattern`,
		name,
		path,
		pattern,
	)

	return e
}
