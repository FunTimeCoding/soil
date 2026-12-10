package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) DownloadLocator(
	_ context.Context,
	_ *proxmox.Storage,
	_ string,
	_ string,
	_ string,
) (*proxmox.Task, error) {
	return &proxmox.Task{UPID: "mock:download"}, nil
}
