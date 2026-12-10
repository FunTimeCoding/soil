package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) GetMachine(
	x context.Context,
	instance string,
	identifier int,
	node string,
) (*proxmox.VirtualMachine, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (*proxmox.VirtualMachine, error) {
			return findMachine(y, c, identifier, node)
		},
	)
}
