package mock_client

import "github.com/funtimecoding/soil/pkg/atlassian/jira/issue"

func (c *Client) IssueLink(key string) string {
	return issue.BuildLink("https://mock.atlassian.net", key)
}
