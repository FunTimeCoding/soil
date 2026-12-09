package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/space"
)

func (c *Client) Spaces(_ context.Context) ([]*space.Space, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return nil, nil
}
