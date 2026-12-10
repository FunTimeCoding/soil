package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) IssuesSimple(
	_ context.Context,
	_ string,
	_ []string,
	_ bool,
) ([]*issue.Issue, error) {
	return c.wrappedIssues()
}
