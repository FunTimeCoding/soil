package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustPostDefault(
	x context.Context,
	text string,
) *model.Post {
	result, e := c.PostDefault(x, text)
	errors.PanicOnError(e)

	return result
}
