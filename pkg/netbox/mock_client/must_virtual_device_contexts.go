package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/virtual_device_context"
)

func (c *Client) MustVirtualDeviceContexts(x context.Context) []*virtual_device_context.Context {
	result, e := c.VirtualDeviceContexts(x)
	errors.PanicOnError(e)

	return result
}
