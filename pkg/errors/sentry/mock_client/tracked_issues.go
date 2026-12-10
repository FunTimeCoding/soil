package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) TrackedIssues(context.Context) ([]*issue.Issue, error) {
	return c.wrappedIssues()
}
