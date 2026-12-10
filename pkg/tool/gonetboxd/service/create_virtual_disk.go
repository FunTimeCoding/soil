package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_disk"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateVirtualDisk(
	x context.Context,
	machine string,
	name string,
	size int32,
) (*virtual_disk.Disk, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*virtual_disk.Disk, error) {
			return s.client.CreateVirtualDisk(y, machine, name, size)
		},
	)
}
