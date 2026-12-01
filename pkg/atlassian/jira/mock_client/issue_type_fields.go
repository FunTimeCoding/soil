package mock_client

import "github.com/andygrunwald/go-jira"

func (c *Client) IssueTypeFields(*jira.MetaIssueType) (map[string]string, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return map[string]string{}, nil
}
