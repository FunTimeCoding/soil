package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) ShutdownContainer(
	_ context.Context,
	_ *proxmox.Container,
) (*proxmox.Task, error) {
	return &proxmox.Task{UPID: "mock:ct-shutdown"}, nil
}
