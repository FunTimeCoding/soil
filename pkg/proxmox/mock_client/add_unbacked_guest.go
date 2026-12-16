package mock_client

import "github.com/luthermonson/go-proxmox"

func (c *Client) AddUnbackedGuest(
	guestType string,
	identifier int,
	name string,
) {
	c.unbacked = append(
		c.unbacked,
		&proxmox.BackupGuestEntry{
			VMID: identifier,
			Type: guestType,
			Name: name,
		},
	)
}
