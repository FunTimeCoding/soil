package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
)

func (c *Client) ListDevices(
	x context.Context,
	_ *string,
) ([]*client.Device, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	return c.DeviceList, c.Failure
}
