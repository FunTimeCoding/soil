package proxmox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/constant"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ShutdownContainer(
	x context.Context,
	v *proxmox.Container,
) (*proxmox.Task, error) {
	return v.Shutdown(
		x,
		constant.ContainerShutdownForce,
		constant.ContainerShutdownTimeout,
	)
}
