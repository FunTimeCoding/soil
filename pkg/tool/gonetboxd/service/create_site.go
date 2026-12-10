package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/site"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateSite(
	x context.Context,
	name string,
) (*site.Site, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*site.Site, error) {
			return s.client.CreateSite(y, name)
		},
	)
}
