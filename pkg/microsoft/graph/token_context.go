package graph

import (
	"context"
	"golang.org/x/oauth2"
)

func (c *Client) tokenContext(x context.Context) context.Context {
	return context.WithValue(x, oauth2.HTTPClient, c.pool.ExchangeClient())
}
