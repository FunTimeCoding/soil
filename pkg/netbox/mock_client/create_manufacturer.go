package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
)

func (c *Client) CreateManufacturer(
	_ context.Context,
	_ string,
) (*manufacturer.Manufacturer, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
