package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/summary"
)

func (s *Store) CountSessionSummaries(
	x context.Context,
	sessionIdentifier string,
) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(summary.Stub()).Where(
		"session_identifier = ?",
		sessionIdentifier,
	).Count(&result).Error
}
