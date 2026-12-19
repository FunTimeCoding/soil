package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/inventory/instance_client"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
)

func guarded[T any](
	x context.Context,
	s *Service,
	instance string,
	f func(context.Context, face.ProxmoxClient) (T, error),
) (T, error) {
	c, e := s.pool.Client(instance)

	if e != nil {
		var result T

		return result, e
	}

	return instance_client.Guarded(x, c, f)
}
