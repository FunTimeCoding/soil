package mock_client

import "context"

func (c *Client) WatchedIssueKeys(x context.Context) ([]string, error) {
	return c.SearchKeys(x, "issue IN watchedIssues() ORDER BY key ASC")
}
