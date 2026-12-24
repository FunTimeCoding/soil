package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/completion"
)

func (s *Store) CountSessionCompletions(
	x context.Context,
	sessionIdentifier string,
) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(completion.Stub()).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Count(&result).Error
}
