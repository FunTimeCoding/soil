package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Manufacturers(x context.Context) ([]*manufacturer.Manufacturer, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*manufacturer.Manufacturer, error) {
			return s.client.Manufacturers(y)
		},
	)
}
