package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/issue"
)

func (c *Client) OpenUserIssues(_ context.Context) ([]*issue.Issue, error) {
	return nil, c.Failure
}
