package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/authorization/client/response"
)

func (c *Client) endSessionLocator(x context.Context) string {
	if c.ensureProvider(x) != nil {
		return ""
	}

	var m response.Discovery

	if e := c.provider.Claims(&m); e != nil {
		return ""
	}

	return m.EndSessionLocator
}
