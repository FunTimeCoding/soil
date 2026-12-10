package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDeviceTagNames(
	x context.Context,
	name string,
) []string {
	result, e := c.DeviceTagNames(x, name)
	errors.PanicOnError(e)

	return result
}
