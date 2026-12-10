package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) Issues(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) ([]*issue.Issue, error) {
	return c.wrappedIssues()
}
