package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Channel(
	_ context.Context,
	identifier string,
) (*model.Channel, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return &model.Channel{Id: identifier}, nil
}
