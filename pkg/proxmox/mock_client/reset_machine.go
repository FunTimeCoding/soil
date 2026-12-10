package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ResetMachine(
	_ context.Context,
	_ *proxmox.VirtualMachine,
) (*proxmox.Task, error) {
	return &proxmox.Task{UPID: "mock:reset"}, nil
}
