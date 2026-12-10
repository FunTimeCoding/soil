package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) ListContainerSnapshots(
	x context.Context,
	instance string,
	identifier int,
	node string,
) ([]*proxmox.ContainerSnapshot, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) ([]*proxmox.ContainerSnapshot, error) {
			ct, e := findContainer(y, c, identifier, node)

			if e != nil {
				return nil, e
			}

			return c.ContainerSnapshots(y, ct)
		},
	)
}
