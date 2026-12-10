package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustVersion(x context.Context) *proxmox.Version {
	result, e := c.Version(x)
	errors.PanicOnError(e)

	return result
}
