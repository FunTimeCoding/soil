package mock_client

import "github.com/funtimecoding/soil/pkg/atlassian/jira/issue/customer"

func (c *Client) CustomerIssues(bool) ([]*customer.Issue, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return []*customer.Issue{}, nil
}
