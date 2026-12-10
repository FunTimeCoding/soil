package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
)

func (s *Service) attempt(
	x context.Context,
	instance string,
	f func(context.Context, face.ProxmoxClient) error,
) error {
	_, e := guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (bool, error) {
			return true, f(y, c)
		},
	)

	return e
}
