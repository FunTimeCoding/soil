package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) PostDefault(
	_ context.Context,
	_ string,
) (*model.Post, error) {
	return nil, c.Failure
}
