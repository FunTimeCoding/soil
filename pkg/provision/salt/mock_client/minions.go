package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (c *Client) Minions(context.Context) ([]response.Minion, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return []response.Minion{}, nil
}
