package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/merge_request"
)

func (c *Client) ProjectMergeRequests(
	x context.Context,
	_ int64,
	_ string,
) ([]*merge_request.Request, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return nil, nil
}
