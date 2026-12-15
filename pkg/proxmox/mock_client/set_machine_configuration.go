package mock_client

import "github.com/luthermonson/go-proxmox"

func (c *Client) SetMachineConfiguration(
	node string,
	identifier int,
	v *proxmox.VirtualMachineConfig,
) {
	c.machines[node][identifier].VirtualMachineConfig = v
}
