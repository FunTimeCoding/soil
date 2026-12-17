package gmail

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
)

func (c *Client) Load(x context.Context) *Client {
	if c.directory != "" {
		system.EnsurePathExists(c.directory)
	}

	c.credential = c.loadCredential()
	c.service = c.loadService(x)

	return c
}
