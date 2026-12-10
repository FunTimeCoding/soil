package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
	"slices"
)

func (c *Client) Jobs(context.Context) ([]response.Job, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	return slices.Clone(c.jobs), nil
}
