package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) AwaitTask(
	_ context.Context,
	_ *proxmox.Task,
	_ int,
) error {
	return nil
}
