package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) DeleteMachine(
	x context.Context,
	instance string,
	identifier int,
	node string,
	purge bool,
) error {
	return s.attempt(
		context.WithoutCancel(x),
		instance,
		func(y context.Context, c face.ProxmoxClient) error {
			vm, e := findMachine(y, c, identifier, node)

			if e != nil {
				return e
			}

			if vm.Status == "running" {
				return conflict.Format(
					"machine %d is running - stop it before deleting",
					identifier,
				)
			}

			task, e := c.DeleteMachine(
				y,
				vm,
				&proxmox.VirtualMachineDeleteOptions{
					Purge:                    proxmox.IntOrBool(purge),
					DestroyUnreferencedDisks: proxmox.IntOrBool(true),
				},
			)

			if e != nil {
				return e
			}

			return c.AwaitTask(y, task, 120)
		},
	)
}
