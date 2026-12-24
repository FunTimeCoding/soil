package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event_metadata"
)

func (s *Store) CountSessionEventMetadata(
	x context.Context,
	sessionIdentifier string,
) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(event_metadata.Stub()).Where(
		"event_identifier IN (?)",
		s.database.WithContext(x).Model(event.Stub()).Select(
			constant.Identifier,
		).Where(
			"session_identifier = ?",
			sessionIdentifier,
		),
	).Count(&result).Error
}
