package mock_client

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/issue"
)

func (c *Client) MustIssuesSimple(
	organization string,
	projects []string,
	verbose bool,
) []*issue.Issue {
	result, e := c.IssuesSimple(organization, projects, verbose)
	errors.PanicOnError(e)

	return result
}
