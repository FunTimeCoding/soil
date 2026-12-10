package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/funtimecoding/soil/pkg/proxmox/node_status"
)

func (s *Service) GetNodeStatus(
	x context.Context,
	instance string,
	node string,
) (*node_status.Status, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (*node_status.Status, error) {
			return c.NodeStatus(y, node)
		},
	)
}
