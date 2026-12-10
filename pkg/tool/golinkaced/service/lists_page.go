package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/list"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ListsPage(
	x context.Context,
	p int,
) (*page.Page[*list.List], error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*page.Page[*list.List], error) {
			return s.client.ListsPage(y, p)
		},
	)
}
