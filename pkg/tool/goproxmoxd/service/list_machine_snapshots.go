package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) ListMachineSnapshots(
	x context.Context,
	instance string,
	identifier int,
	node string,
) ([]*proxmox.VirtualMachineSnapshot, error) {
	return guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) ([]*proxmox.VirtualMachineSnapshot, error) {
			vm, e := findMachine(y, c, identifier, node)

			if e != nil {
				return nil, e
			}

			return c.MachineSnapshots(y, vm)
		},
	)
}
