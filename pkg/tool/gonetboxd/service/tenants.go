package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Tenants(x context.Context) ([]*tenant.Tenant, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*tenant.Tenant, error) {
			return s.client.Tenants(y)
		},
	)
}
