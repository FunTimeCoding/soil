package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
)

func (c *Client) BoardConfiguration(
	x context.Context,
	identifier int,
) (*jira.BoardConfiguration, error) {
	result, r, e := c.client.Board.GetBoardConfigurationWithContext(
		x,
		identifier,
	)

	return result, WrapError(r, e)
}
