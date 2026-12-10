package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Whoami(x context.Context) (*response.User, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*response.User, error) {
			return s.client.Whoami(y)
		},
	)
}
