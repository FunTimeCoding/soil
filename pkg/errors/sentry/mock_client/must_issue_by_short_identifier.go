package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) MustIssueByShortIdentifier(
	x context.Context,
	organization string,
	identifier string,
) *issue.Issue {
	result, e := c.IssueByShortIdentifier(x, organization, identifier)
	errors.PanicOnError(e)

	return result
}
