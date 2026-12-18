package mock_client

import (
	"context"
	"github.com/google/go-github/v93/github"
)

func (c *Client) ProjectIssues(
	_ context.Context,
	_ string,
	_ string,
) ([]*github.Issue, error) {
	return nil, c.Failure
}
