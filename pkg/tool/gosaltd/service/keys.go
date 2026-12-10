package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (s *Service) Keys(x context.Context) (*response.KeysReturn, error) {
	return peer.Guarded(x, s.guard, s.salt.Keys)
}
