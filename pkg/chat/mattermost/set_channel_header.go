package mattermost

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) SetChannelHeader(
	x context.Context,
	h *model.Channel,
	header string,
) (*model.Channel, error) {
	result, r, e := c.client.PatchChannel(
		x,
		h.Id,
		&model.ChannelPatch{Header: &header},
	)

	return result, wrapError(r, e)
}
