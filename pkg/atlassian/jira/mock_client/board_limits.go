package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/board_limit"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
)

func (c *Client) BoardLimits(
	x context.Context,
	identifier int,
) ([]*board_limit.Limit, error) {
	if _, e := c.Board(x, board_query.New().Identifier(identifier)); e != nil {
		return nil, e
	}

	return []*board_limit.Limit{}, nil
}
