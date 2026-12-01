package mock_client

import "github.com/funtimecoding/soil/pkg/atlassian/jira/issue"

func (c *Client) EpicIssues(name string) ([]*issue.Issue, error) {
	return c.SearchFull("parent = %s", name)
}
