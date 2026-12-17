package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
)

func (c *Client) BoardSprints(
	x context.Context,
	identifier int,
) ([]*jira.Sprint, error) {
	if _, e := c.Board(x, board_query.New().Identifier(identifier)); e != nil {
		return nil, e
	}

	return []*jira.Sprint{}, nil
}
