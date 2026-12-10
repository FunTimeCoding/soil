package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Reply(
	_ context.Context,
	_ *model.Channel,
	_ *model.Post,
	_ string,
) (*model.Post, error) {
	return nil, c.Failure
}
