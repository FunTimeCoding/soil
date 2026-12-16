package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) UnbackedGuests(x context.Context) ([]*proxmox.BackupGuestEntry, error) {
	cluster, e := c.Cluster(x)

	if e != nil {
		return nil, e
	}

	return cluster.GuestsNotInBackup(x)
}
