package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/event"
)

func (s *Store) CountEvents(x context.Context) (int64, error) {
	var result int64

	return result, s.database.WithContext(x).Model(event.Stub()).Count(&result).Error
}
