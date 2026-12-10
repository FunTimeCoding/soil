package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) MustSite(
	x context.Context,
	n string,
) *site.Site {
	result, e := c.Site(x, n)
	errors.PanicOnError(e)

	return result
}
