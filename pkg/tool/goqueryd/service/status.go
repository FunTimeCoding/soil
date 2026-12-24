package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/store/status"
)

func (s *Service) Status(x context.Context) (*status.Status, error) {
	return s.store.Status(x)
}
