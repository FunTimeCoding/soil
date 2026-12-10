package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustDeletePost(
	x context.Context,
	p *model.Post,
) {
	errors.PanicOnError(c.DeletePost(x, p))
}
