package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) BoardByName(
	x context.Context,
	name string,
) (*jira.Board, error) {
	boards, e := c.Boards(x)

	if e != nil {
		return nil, e
	}

	for _, b := range boards {
		if b.Name == name {
			return b, nil
		}
	}

	return nil, not_found.New("board", name)
}
