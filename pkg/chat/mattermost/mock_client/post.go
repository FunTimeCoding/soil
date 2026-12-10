package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Post(
	_ context.Context,
	_ *model.Post,
) (*model.Post, error) {
	return nil, c.Failure
}
