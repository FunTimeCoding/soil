package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/service"
	"github.com/funtimecoding/soil/pkg/netbox/service_request"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/service_creation"
)

func (s *Service) CreateService(
	x context.Context,
	c *service_creation.Creation,
) (*service.Service, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*service.Service, error) {
			parentType, parent, identifier, e := s.serviceParent(
				y,
				c.Device,
				c.VirtualMachine,
			)

			if e != nil {
				return nil, e
			}

			r := service_request.New()
			r.ParentType = parentType
			r.ParentIdentifier = identifier
			r.Name = c.Name
			r.Protocol = c.Protocol
			r.Ports = c.Ports
			r.Description = c.Description
			r.DomainNameOverride = c.DomainNameOverride

			if len(c.Addresses) > 0 {
				held, f := s.heldAddresses(y, parentType, parent)

				if f != nil {
					return nil, f
				}

				r.Addresses, f = addressIdentifiers(parent, c.Addresses, held)

				if f != nil {
					return nil, f
				}
			}

			return s.client.CreateService(y, r)
		},
	)
}
