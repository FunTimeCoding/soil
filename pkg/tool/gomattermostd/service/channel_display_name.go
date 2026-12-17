package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/mattermost/mattermost/server/public/model"
	"strings"
)

func (s *Service) ChannelDisplayName(
	x context.Context,
	c *model.Channel,
) string {
	if c.DisplayName != "" {
		return c.DisplayName
	}

	if c.Type != model.ChannelTypeDirect {
		return c.Name
	}

	me, e := s.Me(x)

	if e != nil {
		return c.Name
	}

	for p := range strings.SplitSeq(c.Name, "__") {
		if p != me.Id {
			other, f := s.User(x, user_query.New().Identifier(p))

			if f != nil || other == nil {
				return c.Name
			}

			return other.Username
		}
	}

	return join.Empty(me.Username, " (self)")
}
