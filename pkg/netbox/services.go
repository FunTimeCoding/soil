package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) Services(x context.Context) ([]*service.Service, error) {
	return executeServices(c.client.IpamAPI.IpamServicesList(x))
}
