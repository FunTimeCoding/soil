package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) MustSites(x context.Context) []*site.Site {
	result, e := c.Sites(x)
	errors.PanicOnError(e)

	return result
}
