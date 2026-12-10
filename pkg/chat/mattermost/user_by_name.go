package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) UserByName(
	x context.Context,
	name string,
) (*model.User, error) {
	result, r, e := c.client.GetUserByUsername(
		x,
		name,
		constant.MattermostEmptyEntityTag,
	)

	return result, wrapError(r, e)
}
