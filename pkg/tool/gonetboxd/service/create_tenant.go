package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tenant"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateTenant(
	x context.Context,
	name string,
) (*tenant.Tenant, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*tenant.Tenant, error) {
			return s.client.CreateTenant(y, name)
		},
	)
}
