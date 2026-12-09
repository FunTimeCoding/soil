package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) SearchLimitFull(
	_ context.Context,
	limit int,
	_ string,
	_ ...any,
) ([]*issue.Issue, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return c.first(limit), nil
}
