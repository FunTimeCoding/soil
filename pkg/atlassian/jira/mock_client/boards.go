package mock_client

import "github.com/andygrunwald/go-jira"

func (c *Client) Boards() ([]*jira.Board, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return append([]*jira.Board{}, c.boards...), nil
}
