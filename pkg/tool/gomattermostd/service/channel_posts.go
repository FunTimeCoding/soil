package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/peer"
	"time"
)

func (s *Service) ChannelPosts(
	x context.Context,
	name string,
	since time.Time,
) ([]*post.Post, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*post.Post, error) {
			h, e := s.mattermost.Channel(y, channel_query.New().Name(name))

			if e != nil {
				return nil, e
			}

			return s.mattermost.Posts(y, h, since)
		},
	)
}
