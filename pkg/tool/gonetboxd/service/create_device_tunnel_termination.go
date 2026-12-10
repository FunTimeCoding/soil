package service

import (
	"context"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/tunnel_termination"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateDeviceTunnelTermination(
	x context.Context,
	device string,
	tunnel string,
	interfaceName string,
	role string,
) (*tunnel_termination.Termination, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*tunnel_termination.Termination, error) {
			t, e := s.client.Tunnel(y, tunnel)

			if e != nil {
				return nil, e
			}

			d, e := s.client.Device(y, device)

			if e != nil {
				return nil, e
			}

			i, e := s.client.DeviceInterface(y, d, interfaceName)

			if e != nil {
				return nil, e
			}

			return s.client.CreateTunnelTermination(
				y,
				t,
				netboxConstant.InterfaceAddress,
				int64(i.Identifier),
				role,
			)
		},
	)
}
