package mock_client

import "github.com/funtimecoding/soil/pkg/atlassian/jira/issue"

func (c *Client) FillComments([]*issue.Issue) error {
	if c.Failure != nil {
		return c.Failure
	}

	return c.failures.Caller()
}
