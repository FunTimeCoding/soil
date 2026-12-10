package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) RollbackMachineSnapshot(
	_ context.Context,
	_ *proxmox.VirtualMachine,
	_ string,
) (*proxmox.Task, error) {
	return &proxmox.Task{UPID: "mock:rollback"}, nil
}
