package salt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (c *Client) Jobs(x context.Context) ([]response.Job, error) {
	return c.basic.ListJobs(x)
}
