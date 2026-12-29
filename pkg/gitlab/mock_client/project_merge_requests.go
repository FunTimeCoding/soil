package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/merge_request"
)

func (c *Client) ProjectMergeRequests(
	x context.Context,
	project int64,
	state string,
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

	if state == "" {
		state = constant.OpenedState
	}

	var result []*merge_request.Request

	for _, r := range c.requests {
		if r.Project == project && r.State == state {
			result = append(result, r)
		}
	}

	return result, nil
}
