package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (c *Client) Keys(context.Context) (*response.KeysReturn, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return &c.keys, nil
}
