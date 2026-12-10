package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) updateMachineConfiguration(
	x context.Context,
	c face.ProxmoxClient,
	identifier int,
	node string,
	options []proxmox.VirtualMachineOption,
) error {
	vm, e := findMachine(x, c, identifier, node)

	if e != nil {
		return e
	}

	return c.UpdateMachineConfiguration(x, vm, options...)
}
