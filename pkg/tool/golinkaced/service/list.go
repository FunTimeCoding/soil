package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) List(
	x context.Context,
	name string,
) (*list.List, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*list.List, error) {
			return s.client.List(y, name)
		},
	)
}
