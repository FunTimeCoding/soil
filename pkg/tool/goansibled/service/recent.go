package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
)

func (s *Service) Recent(x context.Context, limit int, status string) ([]run.Run, error) {
	return s.store.Recent(x, limit, status)
}
