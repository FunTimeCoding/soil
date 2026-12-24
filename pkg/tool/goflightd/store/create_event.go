package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
)

func (s *Store) CreateEvent(x context.Context, v event.Event) error {
	return s.database.WithContext(x).Create(&v).Error
}
