package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Users(
	x context.Context,
	page int,
	pageSize int,
) ([]*model.User, error) {
	result, r, e := c.client.GetUsers(
		x,
		page,
		pageSize,
		constant.MattermostEmptyEntityTag,
	)

	return result, wrapError(r, e)
}
