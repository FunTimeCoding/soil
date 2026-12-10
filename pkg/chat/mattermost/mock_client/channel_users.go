package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) ChannelUsers(
	_ context.Context,
	_ *model.Channel,
) ([]*model.User, error) {
	return nil, c.Failure
}
