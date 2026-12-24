package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event_metadata"
)

func (s *Store) UpdateEventMetadata(
	x context.Context,
	eventIdentifier uint,
	key string,
	value string,
) error {
	return s.database.WithContext(x).Model(event_metadata.Stub()).Where(
		"event_identifier = ? AND key = ?",
		eventIdentifier,
		key,
	).Update(constant.Value, value).Error
}
