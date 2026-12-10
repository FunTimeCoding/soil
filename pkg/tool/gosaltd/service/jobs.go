package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (s *Service) Jobs(x context.Context) ([]response.Job, error) {
	return peer.Guarded(x, s.guard, s.salt.Jobs)
}
