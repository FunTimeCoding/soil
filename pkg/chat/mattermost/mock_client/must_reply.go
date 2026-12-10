package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustReply(
	x context.Context,
	h *model.Channel,
	m *model.Post,
	text string,
) *model.Post {
	result, e := c.Reply(x, h, m, text)
	errors.PanicOnError(e)

	return result
}
