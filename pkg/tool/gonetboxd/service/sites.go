package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Sites(x context.Context) ([]*site.Site, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*site.Site, error) {
			return s.client.Sites(y)
		},
	)
}
