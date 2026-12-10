package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/module_bay"
)

func (c *Client) DeviceModuleBays(
	_ context.Context,
	_ string,
) ([]*module_bay.Bay, error) {
	return nil, c.Failure
}
