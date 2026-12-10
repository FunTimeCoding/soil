package mock_client

import (
	"context"
	"github.com/luthermonson/go-proxmox"
)

func (c *Client) UpdateMachineConfiguration(
	_ context.Context,
	_ *proxmox.VirtualMachine,
	_ ...proxmox.VirtualMachineOption,
) error {
	return nil
}
