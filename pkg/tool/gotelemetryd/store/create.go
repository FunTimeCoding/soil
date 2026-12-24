package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
)

func (s *Store) Create(x context.Context, e *usage_event.Event) error {
	return s.mapper.WithContext(x).Create(e).Error
}
