package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) PostDefault(
	x context.Context,
	text string,
) (*model.Post, error) {
	h, e := c.DefaultChannel(x)

	if e != nil {
		return nil, e
	}

	return c.PostSimple(x, h, text)
}
