package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/teams/user"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) me(x context.Context) (*user.User, error) {
	return peer.Guarded(x, s.guard, s.client.Me)
}
