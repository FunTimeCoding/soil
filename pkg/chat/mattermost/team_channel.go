package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) TeamChannel(
	x context.Context,
	name string,
) (*model.Channel, error) {
	return c.ChannelByName(x, c.team, name)
}
