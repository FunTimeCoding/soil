package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateManufacturer(
	x context.Context,
	name string,
) (*manufacturer.Manufacturer, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*manufacturer.Manufacturer, error) {
			return s.client.CreateManufacturer(y, name)
		},
	)
}
