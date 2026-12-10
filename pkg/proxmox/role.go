package proxmox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/proxmox/constant"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) Role(
	x context.Context,
	name string,
) (*proxmox.Permission, error) {
	if name == "" {
		return nil, validation.New("role name is required")
	}

	result, e := c.client.Role(x, name)

	if e != nil {
		return nil, notFound(e, constant.RoleKind, name)
	}

	return &result, nil
}
