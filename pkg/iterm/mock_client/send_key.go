package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) SendKey(
	_ context.Context,
	identifier string,
	key string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if _, okay := c.screens[identifier]; !okay {
		return not_found.Format("session %s not found", identifier)
	}

	c.keys[identifier] = append(c.keys[identifier], key)

	return nil
}
