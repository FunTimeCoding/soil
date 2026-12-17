package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) MustUser(
	x context.Context,
	q *user_query.Query,
) *model.User {
	result, e := c.User(x, q)
	errors.PanicOnError(e)

	return result
}
