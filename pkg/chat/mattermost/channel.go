package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Channel(
	x context.Context,
	identifier string,
) (*model.Channel, error) {
	result, r, e := c.client.GetChannel(x, identifier)

	return result, wrapError(r, e)
}
