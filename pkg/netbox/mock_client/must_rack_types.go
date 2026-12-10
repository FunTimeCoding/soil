package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/rack_type"
)

func (c *Client) MustRackTypes(x context.Context) []*rack_type.Type {
	result, e := c.RackTypes(x)
	errors.PanicOnError(e)

	return result
}
