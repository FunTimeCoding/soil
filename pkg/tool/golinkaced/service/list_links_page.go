package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) ListLinksPage(
	x context.Context,
	identifier int,
	p int,
) (*page.Page[*link.Link], error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*page.Page[*link.Link], error) {
			return s.client.LinksByListPage(y, identifier, p)
		},
	)
}
