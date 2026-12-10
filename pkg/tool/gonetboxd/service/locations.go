package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/location"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Locations(x context.Context) ([]*location.Location, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*location.Location, error) {
			return s.client.Locations(y)
		},
	)
}
