package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) UnbackedGuests(context.Context) ([]*proxmox.BackupGuestEntry, error) {
	return c.unbacked, nil
}
