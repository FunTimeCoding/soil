package proxmox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/refusal_transport"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) CreateMachine(
	x context.Context,
	n *proxmox.Node,
	identifier int,
	options ...proxmox.VirtualMachineOption,
) (*proxmox.Task, error) {
	return n.NewVirtualMachine(
		refusal_transport.WithCaller(x),
		identifier,
		options...,
	)
}
