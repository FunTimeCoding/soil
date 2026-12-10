package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustPools(x context.Context) []*proxmox.Pool {
	result, e := c.Pools(x)
	errors.PanicOnError(e)

	return result
}
