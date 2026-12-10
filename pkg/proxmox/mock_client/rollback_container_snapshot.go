package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) RollbackContainerSnapshot(
	_ context.Context,
	_ *proxmox.Container,
	_ string,
) (*proxmox.Task, error) {
	return &proxmox.Task{UPID: "mock:ct-rollback"}, nil
}
