package store

import (
	"context"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (s *Store) RemoveContext(
	x context.Context,
	collection string,
	pathPrefix string,
) (bool, error) {
	if !strings.HasPrefix(pathPrefix, stringsConstant.Slash) {
		pathPrefix = join.Empty(stringsConstant.Slash, pathPrefix)
	}

	if !strings.HasSuffix(pathPrefix, stringsConstant.Slash) {
		pathPrefix = join.Empty(pathPrefix, stringsConstant.Slash)
	}

	result, e := s.database.ExecContext(
		x,
		"DELETE FROM context WHERE collection = ? AND path_prefix = ?",
		collection,
		pathPrefix,
	)

	if e != nil {
		return false, e
	}

	affected, f := result.RowsAffected()

	return affected > 0, f
}
