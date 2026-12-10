package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/user"
)

func (c *Client) user(x context.Context) (*user.User, error) {
	var result *user.User
	e := c.basic.Get(x, "/user", nil, &result)

	return result, e
}
