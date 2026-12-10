package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
)

func (c *Client) Manufacturers(context.Context) ([]*manufacturer.Manufacturer, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
