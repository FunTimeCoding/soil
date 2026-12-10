package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/bookmark"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (s *Service) Bookmarks(x context.Context) ([]*bookmark.Bookmark, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*bookmark.Bookmark, error) {
			return s.client.Bookmarks(y)
		},
	)
}
