package mock_client

import "github.com/funtimecoding/soil/pkg/atlassian/jira/board_limit"

func (c *Client) BoardLimits(identifier int) ([]*board_limit.Limit, error) {
	if _, e := c.Board(identifier); e != nil {
		return nil, e
	}

	return []*board_limit.Limit{}, nil
}
