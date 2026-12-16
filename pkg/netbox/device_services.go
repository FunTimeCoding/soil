package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) DeviceServices(
	x context.Context,
	device string,
) ([]*service.Service, error) {
	return executeServices(
		c.client.IpamAPI.IpamServicesList(x).Device([]string{device}),
	)
}
