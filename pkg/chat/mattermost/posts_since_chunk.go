package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/post"
	"github.com/mattermost/mattermost/server/public/model"
	"time"
)

func (c *Client) postsSinceChunk(
	x context.Context,
	h *model.Channel,
	since time.Time,
) ([]*model.Post, error) {
	list, r, e := c.client.GetPostsSince(
		x,
		h.Id,
		since.UnixMilli(),
		constant.MattermostCollapsedThreads,
	)

	if e != nil {
		return nil, wrapError(r, e)
	}

	return post.FromList(list, true), nil
}
