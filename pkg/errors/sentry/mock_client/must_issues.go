package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) MustIssues(
	x context.Context,
	organization string,
	projectIdentifier string,
	period string,
) []*issue.Issue {
	result, e := c.Issues(x, organization, projectIdentifier, period)
	errors.PanicOnError(e)

	return result
}
