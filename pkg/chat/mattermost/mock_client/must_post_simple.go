package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustPostSimple(
	x context.Context,
	h *model.Channel,
	text string,
) *model.Post {
	result, e := c.PostSimple(x, h, text)
	errors.PanicOnError(e)

	return result
}
