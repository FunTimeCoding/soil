package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) SetTabColor(
	_ context.Context,
	sessionIdentifier string,
	_ int,
	_ int,
	_ int,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if _, okay := c.screens[sessionIdentifier]; !okay {
		return not_found.Format("session %s not found", sessionIdentifier)
	}

	return nil
}
