package mock_client

import "github.com/funtimecoding/soil/pkg/errors"

func (c *Client) PrintIssueFields(
	projectKey string,
	issueType string,
) {
	p, e := c.MetaProject(projectKey)
	errors.PanicOnError(e)
	t, f := c.MetaIssueType(p, issueType)
	errors.PanicOnError(f)
	_, g := c.IssueTypeFields(t)
	errors.PanicOnError(g)
}
