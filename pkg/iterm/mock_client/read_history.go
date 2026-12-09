package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/iterm/history"
)

func (c *Client) ReadHistory(
	_ context.Context,
	identifier string,
	count int,
) (*history.History, error) {
	if c.Failure != nil {
		return history.Stub(), c.Failure
	}

	if _, okay := c.screens[identifier]; !okay {
		return history.Stub(), not_found.Format(
			"session %s not found",
			identifier,
		)
	}

	result := history.Stub()
	result.Identifier = identifier
	result.TotalScrollback = count

	return result, nil
}
