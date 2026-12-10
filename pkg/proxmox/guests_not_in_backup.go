package proxmox

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) GuestsNotInBackup(x context.Context) ([]*proxmox.BackupGuestEntry, error) {
	cluster, e := c.Cluster(x)

	if e != nil {
		return nil, e
	}

	return cluster.GuestsNotInBackup(x)
}
