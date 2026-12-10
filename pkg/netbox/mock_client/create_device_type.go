package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/device_type"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
)

func (c *Client) CreateDeviceType(
	_ context.Context,
	_ string,
	_ *manufacturer.Manufacturer,
) (*device_type.Type, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
