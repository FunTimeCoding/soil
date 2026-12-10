package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Me(context.Context) (*model.User, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.me, nil
}
