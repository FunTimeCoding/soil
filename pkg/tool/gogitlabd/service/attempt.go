package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
)

func (s *Service) attempt(
	x context.Context,
	instance string,
	f func(
		context.Context,
		face.GitLabClient,
	) error,
) error {
	p, e := s.pool.Client(instance)

	if e != nil {
		return e
	}

	return instance_client.Attempt(x, p, f)
}
