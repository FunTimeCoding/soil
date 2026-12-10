package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/mattermost/mattermost/server/public/model"
	"time"
)

func (s *Service) Posts(
	x context.Context,
	h *model.Channel,
	since time.Time,
) ([]*post.Post, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*post.Post, error) {
			return s.mattermost.Posts(y, h, since)
		},
	)
}
