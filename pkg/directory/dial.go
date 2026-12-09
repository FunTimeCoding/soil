package directory

import (
	"context"
	"crypto/tls"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/go-ldap/ldap/v3"
	"net"
	"strconv"
)

func (c *Client) dial(
	x context.Context,
	transport *tls.Config,
) (net.Conn, error) {
	address := net.JoinHostPort(c.host, strconv.Itoa(c.port))
	d := &net.Dialer{Timeout: ldap.DefaultTimeout}

	if c.insecure {
		return d.DialContext(x, systemConstant.Transmission, address)
	}

	return (&tls.Dialer{NetDialer: d, Config: transport}).DialContext(
		x,
		systemConstant.Transmission,
		address,
	)
}
