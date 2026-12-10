package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) TeamChannel(
	_ context.Context,
	name string,
) (*model.Channel, error) {
	c.record("TeamChannel", name)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return &model.Channel{Id: name, Name: name}, nil
}
