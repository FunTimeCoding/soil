package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/status"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Status(x context.Context) (*status.Status, error) {
	return peer.Guarded(x, s.guard, s.client.Health)
}
