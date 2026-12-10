package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
)

func (c *Client) MustDeviceCables(
	x context.Context,
	device string,
) []*cable.Cable {
	result, e := c.DeviceCables(x, device)
	errors.PanicOnError(e)

	return result
}
