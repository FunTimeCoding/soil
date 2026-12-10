package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Board(
	x context.Context,
	identifier int,
) (*jira.Board, error) {
	result, r, e := c.client.Board.GetBoardWithContext(x, identifier)

	return result, WrapError(r, e)
}
