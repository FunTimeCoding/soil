package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/types/board_query"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"strconv"
)

func (c *Client) Board(
	_ context.Context,
	q *board_query.Query,
) (*jira.Board, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	s := q.Criteria()

	switch s.Criterion {
	case constant.JiraBoardIdentifierCriterion:
		return nil, not_found.New("board", strconv.Itoa(s.Identifier))
	case constant.JiraBoardNameCriterion:
		return nil, not_found.New("board", s.Name)
	default:
		return nil, validation.New(constant.JiraBoardQueryUnset)
	}
}
