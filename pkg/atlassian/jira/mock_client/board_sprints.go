package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) BoardSprints(
	x context.Context,
	identifier int,
) ([]*jira.Sprint, error) {
	if _, e := c.Board(x, identifier); e != nil {
		return nil, e
	}

	return []*jira.Sprint{}, nil
}
