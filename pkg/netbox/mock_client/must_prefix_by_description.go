package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
)

func (c *Client) MustPrefixByDescription(
	x context.Context,
	d string,
) *prefix.Prefix {
	result, e := c.PrefixByDescription(x, d)
	errors.PanicOnError(e)

	return result
}
