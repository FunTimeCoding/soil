package mock_client

import (
	"context"
	"github.com/google/go-github/v93/github"
)

func (c *Client) Organizations(_ context.Context, _ string) ([]*github.Organization, error) {
	return nil, c.Failure
}
