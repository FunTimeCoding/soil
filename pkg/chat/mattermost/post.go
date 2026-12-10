package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Post(
	x context.Context,
	p *model.Post,
) (*model.Post, error) {
	result, r, e := c.client.CreatePost(x, p)

	return result, wrapError(r, e)
}
