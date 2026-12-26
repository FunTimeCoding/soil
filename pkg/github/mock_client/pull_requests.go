package mock_client

import (
	"context"
	"github.com/google/go-github/v94/github"
)

func (c *Client) PullRequests(
	_ context.Context,
	_ string,
	_ string,
) ([]*github.PullRequest, error) {
	return nil, c.Failure
}
