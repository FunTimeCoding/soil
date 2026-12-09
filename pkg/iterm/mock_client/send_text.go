package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) SendText(
	_ context.Context,
	identifier string,
	text string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	s, okay := c.screens[identifier]

	if !okay {
		return not_found.Format("session %s not found", identifier)
	}

	s.Lines = append(s.Lines, text)
	c.screens[identifier] = s

	return nil
}
