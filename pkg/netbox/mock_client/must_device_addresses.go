package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address"
)

func (c *Client) MustDeviceAddresses(
	x context.Context,
	device string,
) []*internet_address.Address {
	result, e := c.DeviceAddresses(x, device)
	errors.PanicOnError(e)

	return result
}
