package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/custom_link"
)

func (c *Client) MustCustomLinks(x context.Context) []*custom_link.Link {
	result, e := c.CustomLinks(x)
	errors.PanicOnError(e)

	return result
}
