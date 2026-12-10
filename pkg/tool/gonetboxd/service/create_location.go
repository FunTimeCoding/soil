package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/location"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateLocation(
	x context.Context,
	name string,
	siteName string,
) (*location.Location, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*location.Location, error) {
			return s.client.CreateLocation(y, name, siteName)
		},
	)
}
