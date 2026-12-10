package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/funtimecoding/soil/pkg/proxmox/network_device"
)

func (s *Service) DeriveHardwareAddress(
	x context.Context,
	instance string,
	identifier int,
) (string, *int, error) {
	address, e := network_device.Derive(s.index(instance), identifier)

	if e != nil {
		return "", nil, e
	}

	holder, f := guarded(
		x,
		s,
		instance,
		func(y context.Context, c face.ProxmoxClient) (*int, error) {
			return s.addressHolder(y, c, address, identifier)
		},
	)

	if f != nil {
		return "", nil, f
	}

	return address, holder, nil
}
