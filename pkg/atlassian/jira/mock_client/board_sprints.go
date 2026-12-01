package mock_client

import "github.com/andygrunwald/go-jira"

func (c *Client) BoardSprints(identifier int) ([]*jira.Sprint, error) {
	if _, e := c.Board(identifier); e != nil {
		return nil, e
	}

	return []*jira.Sprint{}, nil
}
