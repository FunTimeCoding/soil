package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) ListNetworks(
	x context.Context,
	instance string,
	node string,
) (proxmox.NodeNetworks, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (proxmox.NodeNetworks, error) {
			n, e := c.Node(y, node)

			if e != nil {
				return nil, e
			}

			return c.Networks(y, n)
		},
	)
}
