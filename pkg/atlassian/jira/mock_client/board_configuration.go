package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) BoardConfiguration(
	x context.Context,
	identifier int,
) (*jira.BoardConfiguration, error) {
	b, e := c.Board(x, identifier)

	if e != nil {
		return nil, e
	}

	return &jira.BoardConfiguration{ID: b.ID, Name: b.Name}, nil
}
