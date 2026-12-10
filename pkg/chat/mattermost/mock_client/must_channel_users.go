package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustChannelUsers(
	x context.Context,
	h *model.Channel,
) []*model.User {
	result, e := c.ChannelUsers(x, h)
	errors.PanicOnError(e)

	return result
}
