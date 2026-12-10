package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) MustIssuesSimple(
	x context.Context,
	organization string,
	projects []string,
	verbose bool,
) []*issue.Issue {
	result, e := c.IssuesSimple(x, organization, projects, verbose)
	errors.PanicOnError(e)

	return result
}
