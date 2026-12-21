package client

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func (c *Client) WithTrust(roots *x509.CertPool) *Client {
	c.pool.Close()
	c.pool = stall_client.New().Trust(roots).Build()
	c.requester = newRequester(c.issuer).WithClient(c.pool.ExchangeClient())

	return c
}
