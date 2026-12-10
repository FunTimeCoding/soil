package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Users(
	_ context.Context,
	_ int,
	_ int,
) ([]*model.User, error) {
	return nil, c.Failure
}
