package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/module_bay"
)

func (c *Client) MustDeviceModuleBays(
	x context.Context,
	device string,
) []*module_bay.Bay {
	result, e := c.DeviceModuleBays(x, device)
	errors.PanicOnError(e)

	return result
}
