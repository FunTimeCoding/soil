package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) ChannelByName(
	x context.Context,
	_ *model.Team,
	name string,
) (*model.Channel, error) {
	return c.TeamChannel(x, name)
}
