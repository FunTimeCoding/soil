package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) MustTrackedIssues(x context.Context) []*issue.Issue {
	result, e := c.TrackedIssues(x)
	errors.PanicOnError(e)

	return result
}
