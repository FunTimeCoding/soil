package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
)

func (c *Client) MustManufacturers(x context.Context) []*manufacturer.Manufacturer {
	result, e := c.Manufacturers(x)
	errors.PanicOnError(e)

	return result
}
