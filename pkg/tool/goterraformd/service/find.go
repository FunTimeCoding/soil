package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
)

func (s *Service) Find(x context.Context, identifier uint) (*run.Run, error) {
	return s.store.Find(x, identifier)
}
