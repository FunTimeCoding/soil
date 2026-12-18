package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/user_map"
)

func (c *Client) UserMap(x context.Context) *user_map.Map {
	if c.userMap == nil {
		c.userMap = user_map.New(c.Users(x))
	}

	return c.userMap
}
