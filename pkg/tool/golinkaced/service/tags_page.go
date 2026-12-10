package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) TagsPage(
	x context.Context,
	p int,
) (*page.Page[*tag.Tag], error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) (*page.Page[*tag.Tag], error) {
			return s.client.TagsPage(y, p)
		},
	)
}
