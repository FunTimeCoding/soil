package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Channels(
	_ context.Context,
	_ *model.Team,
	_ *model.User,
) ([]*model.Channel, error) {
	return nil, c.Failure
}
