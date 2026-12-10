package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/network_interface"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Interfaces(x context.Context) ([]*network_interface.Interface, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*network_interface.Interface, error) {
			return s.client.Interfaces(y)
		},
	)
}
