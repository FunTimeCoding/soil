package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
)

func (c *Client) MustCables(x context.Context) []*cable.Cable {
	result, e := c.Cables(x)
	errors.PanicOnError(e)

	return result
}
