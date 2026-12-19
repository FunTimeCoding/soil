package netbox

import (
	"context"
	"net"
)

func (c *Client) FindUnusedAddress(
	x context.Context,
	sub *net.IPNet,
) (net.IP, error) {
	addresses, e := c.InternetAddresses(x)

	if e != nil {
		return nil, e
	}

	return addresses.FilterSubnet(sub).FirstUnused(sub), nil
}
