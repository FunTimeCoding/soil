package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/luthermonson/go-proxmox"
)

func (s *Service) CloneMachine(
	x context.Context,
	instance string,
	identifier int,
	node string,
	options *proxmox.VirtualMachineCloneOptions,
) (int, error) {
	return guarded(
		context.WithoutCancel(x),
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (int, error) {
			vm, e := findMachine(y, c, identifier, node)

			if e != nil {
				return 0, e
			}

			newIdentifier, task, e := c.CloneMachine(y, vm, options)

			if e != nil {
				return 0, e
			}

			if f := c.AwaitTask(y, task, 600); f != nil {
				return 0, f
			}

			return newIdentifier, nil
		},
	)
}
