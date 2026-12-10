package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) postPage(
	x context.Context,
	h *model.Channel,
	anchor string,
) (*model.PostList, error) {
	if anchor == "" {
		page, r, e := c.client.GetPostsForChannel(
			x,
			h.Id,
			0,
			constant.MattermostMaxPerPage,
			constant.MattermostEmptyEntityTag,
			constant.MattermostCollapsedThreads,
			false,
		)

		return page, wrapError(r, e)
	}

	page, r, e := c.client.GetPostsBefore(
		x,
		h.Id,
		anchor,
		0,
		constant.MattermostMaxPerPage,
		constant.MattermostEmptyEntityTag,
		constant.MattermostCollapsedThreads,
		false,
	)

	return page, wrapError(r, e)
}
