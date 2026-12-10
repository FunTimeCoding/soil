package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) updateLink(
	x context.Context,
	identifier int,
	patch map[string]any,
) (*link.Link, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*link.Link, error) {
			return s.client.UpdateLink(y, identifier, patch)
		},
	)
}
