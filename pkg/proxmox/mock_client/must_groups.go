package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustGroups(x context.Context) proxmox.Groups {
	result, e := c.Groups(x)
	errors.Panic(e)

	return result
}
