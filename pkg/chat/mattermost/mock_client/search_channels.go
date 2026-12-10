package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) SearchChannels(
	_ context.Context,
	_ *model.Team,
	_ string,
) ([]*model.Channel, error) {
	return nil, c.Failure
}
