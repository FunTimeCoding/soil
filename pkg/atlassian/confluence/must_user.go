package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/user"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustUser(x context.Context) *user.User {
	result, e := c.User(x)
	errors.PanicOnError(e)

	return result
}
