package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) FindPost(
	x context.Context,
	identifier string,
) (*model.Post, error) {
	result, r, e := c.client.GetPost(
		x,
		identifier,
		constant.MattermostEmptyEntityTag,
	)

	return result, wrapError(r, e)
}
