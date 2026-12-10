package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) WipePrefix(
	_ context.Context,
	_ *model.Channel,
	_ string,
) {
}
