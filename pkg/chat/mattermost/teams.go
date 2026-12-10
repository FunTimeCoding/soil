package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Teams(
	x context.Context,
	userIdentifier string,
) ([]*model.Team, error) {
	result, r, e := c.client.GetTeamsForUser(
		x,
		userIdentifier,
		constant.MattermostEmptyEntityTag,
	)

	return result, wrapError(r, e)
}
