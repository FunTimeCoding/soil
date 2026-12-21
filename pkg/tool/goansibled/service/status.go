package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/status"
)

func (s *Service) Status(x context.Context) (*status.Status, error) {
	return s.runner.Status(x)
}
