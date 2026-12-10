package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) CreateList(
	x context.Context,
	name string,
	description string,
) (*list.List, error) {
	return peer.Guarded(
		context.WithoutCancel(x),
		s.guard,
		func(y context.Context) (*list.List, error) {
			return s.client.CreateList(y, name, description)
		},
	)
}
