package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"strconv"
)

func (c *Client) Board(
	_ context.Context,
	identifier int,
) (*jira.Board, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if e := c.failures.Caller(); e != nil {
		return nil, e
	}

	for _, b := range c.boards {
		if b.ID == identifier {
			return b, nil
		}
	}

	return nil, not_found.New("board", strconv.Itoa(identifier))
}
