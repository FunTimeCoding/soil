package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustUser(
	x context.Context,
	identifier string,
) *model.User {
	result, e := c.User(x, identifier)
	errors.PanicOnError(e)

	return result
}
