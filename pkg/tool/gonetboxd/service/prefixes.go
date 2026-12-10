package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Prefixes(x context.Context) ([]*prefix.Prefix, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*prefix.Prefix, error) {
			return s.client.Prefixes(y)
		},
	)
}
