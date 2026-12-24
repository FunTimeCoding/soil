package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
)

func (s *Service) Recent(x context.Context, limit int) ([]run.Run, error) {
	return s.store.Recent(x, limit, "")
}
