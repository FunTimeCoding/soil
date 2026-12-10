package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_machine"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateVirtualMachine(
	x context.Context,
	name string,
	cluster string,
) (*virtual_machine.Machine, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*virtual_machine.Machine, error) {
			c, e := s.client.Cluster(y, cluster)

			if e != nil {
				return nil, e
			}

			return s.client.CreateVirtualMachine(y, name, c)
		},
	)
}
