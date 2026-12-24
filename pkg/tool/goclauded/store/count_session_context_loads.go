package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/context_load"
)

func (s *Store) CountSessionContextLoads(
	x context.Context,
	sessionIdentifier string,
) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(context_load.Stub()).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Count(&result).Error
}
