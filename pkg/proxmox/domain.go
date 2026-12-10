package proxmox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/proxmox/constant"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Domain(
	x context.Context,
	name string,
) (*proxmox.Domain, error) {
	if name == "" {
		return nil, validation.New("domain name is required")
	}

	result, e := c.client.Domain(x, name)

	if e != nil {
		return nil, notFound(e, constant.DomainKind, name)
	}

	return result, nil
}
