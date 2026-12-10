package service

import (
	"context"
	chatConstant "github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/thread"
)

func (s *Service) unresolved(
	x context.Context,
	p *post.Post,
) (*thread.Thread, error) {
	if p.Raw.RootId != "" {
		return nil, nil
	}

	done, e := s.mattermost.PostHasReaction(
		x,
		p.Raw,
		chatConstant.MattermostDoneReaction,
	)

	if e != nil || done {
		return nil, e
	}

	replies, f := s.mattermost.Thread(x, p.Raw)

	if f != nil {
		return nil, f
	}

	return thread.New(p, replies), nil
}
