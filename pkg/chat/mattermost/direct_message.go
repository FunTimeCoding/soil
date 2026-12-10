package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) DirectMessage(
	x context.Context,
	u *model.User,
	text string,
) (*model.Post, error) {
	me, e := c.Me(x)

	if e != nil {
		return nil, e
	}

	channel, r, e := c.client.CreateDirectChannel(x, me.Id, u.Id)

	if e != nil {
		return nil, wrapError(r, e)
	}

	return c.PostSimple(x, channel, text)
}
