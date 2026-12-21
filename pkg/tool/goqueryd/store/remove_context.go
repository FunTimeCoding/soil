package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"strings"
)

func (s *Store) RemoveContext(
	collection string,
	pathPrefix string,
) bool {
	if !strings.HasPrefix(pathPrefix, stringsConstant.Slash) {
		pathPrefix = join.Empty(stringsConstant.Slash, pathPrefix)
	}

	if !strings.HasSuffix(pathPrefix, stringsConstant.Slash) {
		pathPrefix = join.Empty(pathPrefix, stringsConstant.Slash)
	}

	result, e := s.database.Exec(
		"DELETE FROM context WHERE collection = ? AND path_prefix = ?",
		collection,
		pathPrefix,
	)
	errors.Panic(e)
	affected, e := result.RowsAffected()
	errors.Panic(e)

	return affected > 0
}
