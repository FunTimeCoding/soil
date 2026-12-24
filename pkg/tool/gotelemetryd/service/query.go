package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/types/query_option"
)

func (s *Service) Query(x context.Context, o *query_option.Option) ([]usage_event.Event, error) {
	return s.store.Recent(x, o)
}
