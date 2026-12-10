package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ResizeDisk(
	_ context.Context,
	_ *proxmox.VirtualMachine,
	_ string,
	_ string,
) (*proxmox.Task, error) {
	return &proxmox.Task{UPID: "mock:resize"}, nil
}
