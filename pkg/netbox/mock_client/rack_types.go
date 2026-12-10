package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/rack_type"
)

func (c *Client) RackTypes(context.Context) ([]*rack_type.Type, error) {
	return nil, c.Failure
}
