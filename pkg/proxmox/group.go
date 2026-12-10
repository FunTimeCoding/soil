package proxmox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/proxmox/constant"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Group(
	x context.Context,
	name string,
) (*proxmox.Group, error) {
	if name == "" {
		return nil, validation.New("group name is required")
	}

	result, e := c.client.Group(x, name)

	if e != nil {
		return nil, notFound(e, constant.GroupKind, name)
	}

	return result, nil
}
