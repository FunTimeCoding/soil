package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) StorageContent(
	x context.Context,
	s *proxmox.Storage,
) ([]*proxmox.StorageContent, error) {
	return s.GetContent(x)
}
