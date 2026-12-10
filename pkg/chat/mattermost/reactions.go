package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Reactions(
	x context.Context,
	p *model.Post,
) ([]*model.Reaction, error) {
	result, r, e := c.client.GetReactions(x, p.Id)

	return result, wrapError(r, e)
}
