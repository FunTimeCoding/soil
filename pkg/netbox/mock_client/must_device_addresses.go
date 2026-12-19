package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/internet_address_list"
)

func (c *Client) MustDeviceAddresses(
	x context.Context,
	device string,
) internet_address_list.List {
	result, e := c.DeviceAddresses(x, device)
	errors.PanicOnError(e)

	return result
}
