package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) UpdateList(
	x context.Context,
	identifier int,
	patch map[string]any,
) (*list.List, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*list.List, error) {
			return s.client.UpdateList(y, identifier, patch)
		},
	)
}
