package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustPost(
	x context.Context,
	p *model.Post,
) *model.Post {
	result, e := c.Post(x, p)
	errors.PanicOnError(e)

	return result
}
