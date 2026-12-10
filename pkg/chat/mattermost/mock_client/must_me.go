package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustMe(x context.Context) *model.User {
	result, e := c.Me(x)
	errors.PanicOnError(e)

	return result
}
