package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
)

func (s *Service) LatestPosts(
	x context.Context,
	h *model.Channel,
	limit int,
) ([]*post.Post, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*post.Post, error) {
			return s.mattermost.RecentPosts(y, h, limit)
		},
	)
}
