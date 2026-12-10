package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Boards(x context.Context) ([]*jira.Board, error) {
	var result []*jira.Board
	v, r, e := c.client.Board.GetAllBoardsWithContext(x, nil)

	if e != nil {
		return nil, WrapError(r, e)
	}

	for _, b := range v.Values {
		result = append(result, &b)
	}

	return result, nil
}
