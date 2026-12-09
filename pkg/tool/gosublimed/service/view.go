package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/sublime/view"
)

func (s *Service) View(
	x context.Context,
	identifier int,
) (*view.View, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*view.View, error) {
			return s.client.View(y, identifier)
		},
	)
}
