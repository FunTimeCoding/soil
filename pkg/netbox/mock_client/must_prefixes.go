package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
)

func (c *Client) MustPrefixes(x context.Context) []*prefix.Prefix {
	result, e := c.Prefixes(x)
	errors.PanicOnError(e)

	return result
}
