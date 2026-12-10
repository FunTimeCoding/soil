package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (s *Service) Job(
	x context.Context,
	identifier string,
) (*response.Job, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*response.Job, error) {
			return s.salt.Job(y, identifier)
		},
	)
}
