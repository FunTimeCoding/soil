package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) SetInterfaceEthernetPower(
	x context.Context,
	device string,
	interfaceName string,
	mode string,
	kind string,
) (*network.Interface, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*network.Interface, error) {
			d, e := s.client.Device(y, device)

			if e != nil {
				return nil, e
			}

			return s.client.SetInterfaceEthernetPower(
				y,
				d,
				interfaceName,
				mode,
				kind,
			)
		},
	)
}
