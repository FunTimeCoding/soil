package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) GetEntryPassword(
	_ context.Context,
	identifier string,
) (string, error) {
	if c.Failure != nil {
		return "", c.Failure
	}

	password, found := c.Passwords[identifier]

	if !found {
		return "", not_found.New("entry", identifier)
	}

	return password, nil
}
