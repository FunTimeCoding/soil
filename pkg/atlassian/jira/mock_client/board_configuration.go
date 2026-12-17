package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
)

func (c *Client) BoardConfiguration(
	x context.Context,
	identifier int,
) (*jira.BoardConfiguration, error) {
	b, e := c.Board(x, board_query.New().Identifier(identifier))

	if e != nil {
		return nil, e
	}

	return &jira.BoardConfiguration{ID: b.ID, Name: b.Name}, nil
}
