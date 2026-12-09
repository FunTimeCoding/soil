package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) SetTabTitle(
	_ context.Context,
	tabIdentifier string,
	title string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	for i, s := range c.sessions {
		if s.TabIdentifier == tabIdentifier {
			c.sessions[i].TabTitle = title

			return nil
		}
	}

	return not_found.Format("tab %s not found", tabIdentifier)
}
