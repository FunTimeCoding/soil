package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustChannel(
	x context.Context,
	identifier string,
) *model.Channel {
	result, e := c.Channel(x, identifier)
	errors.PanicOnError(e)

	return result
}
