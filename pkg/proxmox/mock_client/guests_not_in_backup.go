package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) GuestsNotInBackup(context.Context) ([]*proxmox.BackupGuestEntry, error) {
	return c.notInBackup, nil
}
