package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Team(
	x context.Context,
	name string,
) (*model.Team, error) {
	result, r, e := c.client.GetTeamByName(
		x,
		name,
		constant.MattermostEmptyEntityTag,
	)

	return result, wrapError(r, e)
}
