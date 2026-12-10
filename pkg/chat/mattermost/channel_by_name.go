package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) ChannelByName(
	x context.Context,
	t *model.Team,
	name string,
) (*model.Channel, error) {
	result, r, e := c.client.GetChannelByName(
		x,
		name,
		t.Id,
		constant.MattermostEmptyEntityTag,
	)

	return result, wrapError(r, e)
}
