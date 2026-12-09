package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/basic/response"
)

func (c *Client) SearchLimitV3(
	_ context.Context,
	limit int,
	_ string,
	_ ...any,
) ([]*response.Issue, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return responses(c.first(limit)), nil
}
