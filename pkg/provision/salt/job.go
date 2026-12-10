package salt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (c *Client) Job(
	x context.Context,
	identifier string,
) (*response.Job, error) {
	return c.basic.LookupJob(x, identifier)
}
