package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Store) CountSessionEventsExcluding(
	x context.Context,
	sessionIdentifier string,
	kinds []string,
) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(event.Stub()).Where(
		"session_identifier = ? AND kind NOT IN ?",
		sessionIdentifier,
		kinds,
	).Count(&result).Error
}
