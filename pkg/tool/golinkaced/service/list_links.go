package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ListLinks(
	x context.Context,
	identifier int,
) ([]*link.Link, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*link.Link, error) {
			return s.client.ListLinks(y, identifier)
		},
	)
}
