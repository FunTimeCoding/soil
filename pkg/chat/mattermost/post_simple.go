package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) PostSimple(
	x context.Context,
	h *model.Channel,
	text string,
) (*model.Post, error) {
	return c.Post(x, &model.Post{ChannelId: h.Id, Message: text})
}
