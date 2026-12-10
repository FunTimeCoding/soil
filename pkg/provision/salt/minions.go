package salt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (c *Client) Minions(x context.Context) ([]response.Minion, error) {
	return c.basic.ListMinions(x)
}
