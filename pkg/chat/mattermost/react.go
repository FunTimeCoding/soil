package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) React(
	x context.Context,
	p *model.Post,
	emoji string,
) error {
	me, e := c.Me(x)

	if e != nil {
		return e
	}

	_, r, f := c.client.SaveReaction(
		x,
		&model.Reaction{UserId: me.Id, PostId: p.Id, EmojiName: emoji},
	)

	return wrapError(r, f)
}
