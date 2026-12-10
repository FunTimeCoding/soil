package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (s *Service) Minions(x context.Context) ([]response.Minion, error) {
	return peer.Guarded(x, s.guard, s.salt.Minions)
}
