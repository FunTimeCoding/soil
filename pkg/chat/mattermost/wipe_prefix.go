package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
	"strings"
)

func (c *Client) WipePrefix(
	x context.Context,
	h *model.Channel,
	prefix string,
) {
	me := c.MustMe(x)

	for _, p := range c.MustRecentPosts(x, h, 0) {
		if !strings.HasPrefix(p.Raw.Message, prefix) || p.Raw.UserId != me.Id {
			continue
		}

		c.MustDeletePost(x, p.Raw)
	}
}
