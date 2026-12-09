package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) Search(
	x context.Context,
	_ string,
	_ ...any,
) ([]*issue.Issue, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Wait(x); e != nil {
		return nil, e
	}

	return c.Issues, nil
}
