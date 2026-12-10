package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) RemoveVirtualTag(
	x context.Context,
	name string,
	tag string,
) (*virtual_machine.Machine, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*virtual_machine.Machine, error) {
			return s.client.RemoveVirtualTag(y, name, tag)
		},
	)
}
