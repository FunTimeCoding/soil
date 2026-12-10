package proxmox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/refusal_transport"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) UpdateMachineConfiguration(
	x context.Context,
	v *proxmox.VirtualMachine,
	options ...proxmox.VirtualMachineOption,
) error {
	return v.ConfigSync(refusal_transport.WithCaller(x), options...)
}
