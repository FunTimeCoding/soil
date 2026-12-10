package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) DeviceExists(
	x context.Context,
	name string,
) (bool, error) {
	_, e := c.Device(x, name)

	if e != nil {
		if not_found.Is(e) {
			return false, nil
		}

		return false, e
	}

	return true, nil
}
