package counting_mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) TeamChannel(
	x context.Context,
	name string,
) (*model.Channel, error) {
	c.teamChannel.Add(1)

	return c.Client.TeamChannel(x, name)
}
