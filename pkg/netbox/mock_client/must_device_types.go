package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
)

func (c *Client) MustDeviceTypes(x context.Context) []*device_type.Type {
	result, e := c.DeviceTypes(x)
	errors.PanicOnError(e)

	return result
}
