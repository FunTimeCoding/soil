package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UpdateTag(
	x context.Context,
	identifier int,
	patch map[string]any,
) (*tag.Tag, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*tag.Tag, error) {
			return s.client.UpdateTag(y, identifier, patch)
		},
	)
}
