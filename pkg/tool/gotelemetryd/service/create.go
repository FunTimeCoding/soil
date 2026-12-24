package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
)

func (s *Service) Create(x context.Context, e *usage_event.Event) error {
	return s.store.Create(x, e)
}
