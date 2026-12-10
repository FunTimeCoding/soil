package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"net"
)

func (c *Client) MustFindUnusedAddress(
	x context.Context,
	sub *net.IPNet,
) net.IP {
	result, e := c.FindUnusedAddress(x, sub)
	errors.PanicOnError(e)

	return result
}
