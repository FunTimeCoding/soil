package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateTag(
	x context.Context,
	name string,
) (*tag.Tag, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*tag.Tag, error) {
			return s.client.CreateTag(y, name)
		},
	)
}
