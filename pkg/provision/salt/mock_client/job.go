package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (c *Client) Job(
	_ context.Context,
	identifier string,
) (*response.Job, error) {
	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	for _, j := range c.jobs {
		if j.JID == identifier {
			return &j, nil
		}
	}

	return nil, not_found.New("job", identifier)
}
