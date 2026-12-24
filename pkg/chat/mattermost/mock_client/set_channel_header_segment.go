package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) SetChannelHeaderSegment(
	_ context.Context,
	_ *model.Channel,
	_ string,
	_ string,
	_ string,
) (*model.Channel, error) {
	return nil, c.Failure
}
