package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) MustDomains(x context.Context) proxmox.Domains {
	result, e := c.Domains(x)
	errors.PanicOnError(e)

	return result
}
