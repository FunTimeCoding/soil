package service

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/funtimecoding/soil/pkg/proxmox/network_device"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/model_context/argument/create_machine"
)

func (s *Service) provisionMachine(
	x context.Context,
	c face.ProxmoxClient,
	instance string,
	m *create_machine.Machine,
) (int, error) {
	identifier := m.Identifier

	if identifier <= 0 {
		v, e := c.NextIdentifier(x)

		if e != nil {
			return 0, e
		}

		identifier = v
	}

	if m.HardwareAddress == "" {
		address, e := network_device.Derive(s.index(instance), identifier)

		if e != nil {
			return 0, e
		}

		m.HardwareAddress = address
	}

	node, e := c.Node(x, m.Node)

	if e != nil {
		return 0, e
	}

	options := m.BuildOptions()
	task, e := c.CreateMachine(x, node, identifier, options...)

	if e != nil {
		return 0, e
	}

	e = c.AwaitTask(x, task, 300)

	if e != nil {
		return 0, e
	}

	if m.DiskImport != "" {
		diskSize := m.DiskSize

		if diskSize == 0 {
			diskSize = 32
		}

		vm, e := c.Machine(x, node, identifier)

		if e != nil {
			return 0, e
		}

		resizeTask, e := c.ResizeDisk(
			x,
			vm,
			constant.PrimaryDiskOption,
			fmt.Sprintf("%dG", diskSize),
		)

		if e != nil {
			return 0, e
		}

		e = c.AwaitTask(x, resizeTask, 120)

		if e != nil {
			return 0, e
		}
	}

	if m.Start {
		vm, e := c.Machine(x, node, identifier)

		if e != nil {
			return 0, e
		}

		startTask, e := c.StartMachine(x, vm)

		if e != nil {
			return 0, e
		}

		e = c.AwaitTask(x, startTask, 120)

		if e != nil {
			return 0, e
		}
	}

	return identifier, nil
}
