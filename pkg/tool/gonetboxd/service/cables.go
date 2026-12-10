package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Cables(x context.Context) ([]*cable.Cable, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*cable.Cable, error) {
			return s.client.Cables(y)
		},
	)
}
