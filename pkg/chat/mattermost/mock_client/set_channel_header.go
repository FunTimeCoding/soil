package mock_client

import (
	"context"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) SetChannelHeader(
	x context.Context,
	h *model.Channel,
	header string,
) (*model.Channel, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	c.record("SetChannelHeader", h.Name, header)

	if c.Failure != nil {
		return nil, c.Failure
	}

	return &model.Channel{Id: h.Id, Name: h.Name, Header: header}, nil
}
