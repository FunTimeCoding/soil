package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) GetContainer(
	x context.Context,
	instance string,
	identifier int,
	node string,
) (*proxmox.Container, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (*proxmox.Container, error) {
			return findContainer(y, c, identifier, node)
		},
	)
}
