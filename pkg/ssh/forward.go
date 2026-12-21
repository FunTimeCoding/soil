package ssh

import (
	"context"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"net"
)

func (c *Client) Forward(
	x context.Context,
	address string,
) (net.Conn, error) {
	d, e := c.dialed()

	if e != nil {
		return nil, e
	}

	return d.DialContext(x, systemConstant.Transmission, address)
}
