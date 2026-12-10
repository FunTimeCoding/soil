package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Reply(
	x context.Context,
	h *model.Channel,
	m *model.Post,
	text string,
) (*model.Post, error) {
	return c.Post(x, &model.Post{ChannelId: h.Id, RootId: m.Id, Message: text})
}
