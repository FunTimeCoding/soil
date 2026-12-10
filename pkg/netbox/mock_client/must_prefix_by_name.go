package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/prefix"
)

func (c *Client) MustPrefixByName(
	x context.Context,
	n string,
) *prefix.Prefix {
	result, e := c.PrefixByName(x, n)
	errors.PanicOnError(e)

	return result
}
