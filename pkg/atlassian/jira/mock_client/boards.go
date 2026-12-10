package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) Boards(context.Context) ([]*jira.Board, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	return append([]*jira.Board{}, c.boards...), nil
}
