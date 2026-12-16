package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) VirtualMachineServices(
	x context.Context,
	machine string,
) ([]*service.Service, error) {
	return executeServices(
		c.client.IpamAPI.IpamServicesList(x).VirtualMachine([]string{machine}),
	)
}
