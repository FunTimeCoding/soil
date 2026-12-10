package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateDevice(
	x context.Context,
	name string,
	role string,
	deviceType string,
	site string,
	tenantName string,
	tags []string,
) (*device.Device, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*device.Device, error) {
			r, e := s.client.DeviceRole(y, role)

			if e != nil {
				return nil, e
			}

			t, e := s.client.DeviceType(y, deviceType)

			if e != nil {
				return nil, e
			}

			i, e := s.client.Site(y, site)

			if e != nil {
				return nil, e
			}

			var n *tenant.Tenant

			if tenantName != "" {
				n, e = s.client.Tenant(y, tenantName)

				if e != nil {
					return nil, e
				}
			}

			return s.client.CreateDevice(y, name, r, tags, t, i, n)
		},
	)
}
