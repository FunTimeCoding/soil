package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) DownloadLocator(
	x context.Context,
	s *proxmox.Storage,
	content string,
	filename string,
	l string,
) (*proxmox.Task, error) {
	return s.DownloadURL(x, content, filename, l)
}
