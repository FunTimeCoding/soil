package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/search_result"
)

func (c *Client) Search(
	_ context.Context,
	query string,
	a ...any,
) ([]*search_result.Result, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return nil, nil
}
