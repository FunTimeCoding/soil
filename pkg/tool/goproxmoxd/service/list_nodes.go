package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) ListNodes(
	x context.Context,
	instance string,
) (proxmox.NodeStatuses, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (proxmox.NodeStatuses, error) {
			return c.Nodes(y)
		},
	)
}
