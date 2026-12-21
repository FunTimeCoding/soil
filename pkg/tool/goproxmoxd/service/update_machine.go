package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/model_context/argument/update_machine"
	"github.com/luthermonson/go-proxmox"
	"strings"
)

func (s *Service) UpdateMachine(
	x context.Context,
	instance string,
	a *update_machine.Machine,
) error {
	if e := a.Validate(); e != nil {
		return e
	}

	var options []proxmox.VirtualMachineOption

	if a.Name != "" {
		options = append(
			options,
			proxmox.VirtualMachineOption{
				Name:  constant.NameOption,
				Value: a.Name,
			},
		)
	}

	if a.Tags != "" {
		options = append(
			options,
			proxmox.VirtualMachineOption{
				Name:  constant.TagsOption,
				Value: a.Tags,
			},
		)
	}

	if a.AutoStart != nil {
		value := 0

		if *a.AutoStart {
			value = 1
		}

		options = append(
			options,
			proxmox.VirtualMachineOption{
				Name:  constant.AutoStartOption,
				Value: value,
			},
		)
	}

	if a.Cores > 0 {
		options = append(
			options,
			proxmox.VirtualMachineOption{
				Name:  constant.CoresOption,
				Value: a.Cores,
			},
		)
	}

	if a.Memory > 0 {
		options = append(
			options,
			proxmox.VirtualMachineOption{
				Name:  constant.MemoryOption,
				Value: a.Memory,
			},
		)
	}

	if a.Description != "" {
		options = append(
			options,
			proxmox.VirtualMachineOption{
				Name:  constant.DescriptionOption,
				Value: a.Description,
			},
		)
	}

	if a.Delete != "" {
		options = append(
			options,
			proxmox.VirtualMachineOption{
				Name:  constant.DeleteOption,
				Value: strings.TrimSpace(a.Delete),
			},
		)
	}

	return s.attempt(
		context.WithoutCancel(x),
		instance,
		func(y context.Context, c face.ProxmoxClient) error {
			return s.updateMachineConfiguration(
				y,
				c,
				a.Identifier,
				a.Node,
				options,
			)
		},
	)
}
