package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustDirectMessage(
	x context.Context,
	u *model.User,
	text string,
) *model.Post {
	result, e := c.DirectMessage(x, u, text)
	errors.PanicOnError(e)

	return result
}
