package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
)

func (c *Client) EpicIssues(
	x context.Context,
	name string,
) ([]*issue.Issue, error) {
	return c.SearchFull(x, "parent = %s", name)
}
