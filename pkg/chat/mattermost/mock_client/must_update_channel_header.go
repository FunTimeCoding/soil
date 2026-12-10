package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustUpdateChannelHeader(
	x context.Context,
	h *model.Channel,
	prefix string,
	text string,
	separator string,
) *model.Channel {
	result, e := c.UpdateChannelHeader(x, h, prefix, text, separator)
	errors.PanicOnError(e)

	return result
}
