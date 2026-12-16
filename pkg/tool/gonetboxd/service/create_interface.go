package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/network"
	"github.com/funtimecoding/soil/pkg/peer"
	"net"
)

func (s *Service) CreateInterface(
	x context.Context,
	device string,
	name string,
	interfaceType string,
	address string,
	managementOnly bool,
) (*network.Interface, error) {
	var h net.HardwareAddr

	if address != "" {
		var e error
		h, e = physicalAddress(address)

		if e != nil {
			return nil, e
		}
	}

	return peer.GuardedWrite(
		x,
		s.guard,
		func(y context.Context) (*network.Interface, error) {
			d, e := s.client.Device(y, device)

			if e != nil {
				return nil, e
			}

			result, e := s.client.CreateInterface(
				y,
				d,
				name,
				netbox.BulkInterfaceRequestType(interfaceType),
			)

			if e != nil {
				return nil, e
			}

			if managementOnly {
				result, e = s.client.SetInterfaceManagementOnly(
					y,
					d,
					name,
					true,
				)

				if e != nil {
					return nil, e
				}
			}

			if h == nil {
				return result, nil
			}

			if _, f := s.client.CreatePhysicalInterface(
				y,
				h,
				"",
				result,
			); f != nil {
				return nil, f
			}

			return result, nil
		},
	)
}
