package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/tag"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Tags(x context.Context) ([]*tag.Tag, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*tag.Tag, error) {
			return s.client.Tags(y)
		},
	)
}
