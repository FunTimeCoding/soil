package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/thread"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/peer"
	"time"
)

func (s *Service) UnresolvedThreads(
	x context.Context,
	name string,
	since time.Time,
) ([]*thread.Thread, error) {
	return peer.Guarded(
		x,
		s.guard,
		func(y context.Context) ([]*thread.Thread, error) {
			h, e := s.mattermost.Channel(y, channel_query.New().Name(name))

			if e != nil {
				return nil, e
			}

			posts, f := s.mattermost.Posts(y, h, since)

			if f != nil {
				return nil, f
			}

			var result []*thread.Thread

			for _, p := range posts {
				t, g := s.unresolved(y, p)

				if g != nil {
					return nil, g
				}

				if t != nil {
					result = append(result, t)
				}
			}

			return result, nil
		},
	)
}
