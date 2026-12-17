package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
	"github.com/funtimecoding/soil/pkg/errors/validation"
)

func (c *Client) Board(
	x context.Context,
	q *board_query.Query,
) (*jira.Board, error) {
	s := q.Criteria()

	switch s.Criterion {
	case constant.JiraBoardIdentifierCriterion:
		result, r, e := c.client.Board.GetBoardWithContext(x, s.Identifier)

		return result, WrapError(r, e)
	case constant.JiraBoardNameCriterion:
		return c.exactBoard(x, s.Name)
	default:
		return nil, validation.New(constant.JiraBoardQueryUnset)
	}
}
