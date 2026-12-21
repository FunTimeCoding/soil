package ssh

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"golang.org/x/crypto/ssh"
	"net"
	"strconv"
)

func (c *Client) Dial(x context.Context) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.client != nil {
		return nil
	}

	callback, e := c.hostKeyCallback()

	if e != nil {
		return e
	}

	method, agent, f := c.authenticate()

	if f != nil {
		return f
	}

	if agent != nil {
		defer errors.LogClose(agent)
	}

	address := net.JoinHostPort(c.host, strconv.Itoa(c.port))
	configuration := &ssh.ClientConfig{
		User:            c.user,
		Auth:            []ssh.AuthMethod{method},
		HostKeyCallback: callback,
	}

	if c.secure {
		configuration.HostKeyAlgorithms = hostKeyAlgorithms(callback, address)
	}

	if len(c.keyExchanges) > 0 {
		configuration.KeyExchanges = c.keyExchanges
	}

	var d net.Dialer
	n, g := d.DialContext(x, systemConstant.Transmission, address)

	if g != nil {
		return c.dialFailure(x, g)
	}

	stop := context.AfterFunc(x, func() { errors.LogReclose(n) })
	connection, channels, requests, h := ssh.NewClientConn(
		n,
		address,
		configuration,
	)
	stop()

	if h != nil {
		errors.LogReclose(n)

		return c.dialFailure(x, h)
	}

	if x.Err() != nil {
		errors.LogReclose(connection)

		return c.dialFailure(x, x.Err())
	}

	c.client = ssh.NewClient(connection, channels, requests)

	return nil
}
