package mock_client

import "github.com/funtimecoding/soil/pkg/atlassian/jira/issue"

func (c *Client) first(limit int) []*issue.Issue {
	if limit < len(c.Issues) {
		return c.Issues[:limit]
	}

	return c.Issues
}
