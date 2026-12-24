package store

import (
	"context"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (s *Store) AddContext(
	x context.Context,
	collection string,
	pathPrefix string,
	description string,
) error {
	if !strings.HasPrefix(pathPrefix, stringsConstant.Slash) {
		pathPrefix = join.Empty(stringsConstant.Slash, pathPrefix)
	}

	if !strings.HasSuffix(pathPrefix, stringsConstant.Slash) {
		pathPrefix = join.Empty(pathPrefix, stringsConstant.Slash)
	}

	_, e := s.database.ExecContext(
		x,
		`INSERT INTO context (collection, path_prefix, description)
		VALUES (?, ?, ?)
		ON CONFLICT(collection, path_prefix) DO UPDATE SET
			description = excluded.description`,
		collection,
		pathPrefix,
		description,
	)

	return e
}
