package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	netboxChange "github.com/funtimecoding/soil/pkg/netbox/service_change"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/service_change"
)

func (s *Service) UpdateService(
	x context.Context,
	identifier int64,
	c *service_change.Change,
) (*service.Service, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*service.Service, error) {
			d := netboxChange.New()
			d.Name = c.Name
			d.Protocol = c.Protocol
			d.Ports = c.Ports
			d.Description = c.Description
			d.DomainNameOverride = c.DomainNameOverride

			if c.Addresses != nil {
				existing, e := s.client.ServiceByIdentifier(y, identifier)

				if e != nil {
					return nil, e
				}

				held, f := s.heldAddresses(
					y,
					existing.ParentType,
					existing.Parent,
				)

				if f != nil {
					return nil, f
				}

				addresses, g := addressIdentifiers(
					existing.Parent,
					*c.Addresses,
					held,
				)

				if g != nil {
					return nil, g
				}

				d.Addresses = &addresses
			}

			return s.client.UpdateService(y, identifier, d)
		},
	)
}
