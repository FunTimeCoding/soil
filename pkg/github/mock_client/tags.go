package mock_client

import (
	"context"
	"github.com/google/go-github/v93/github"
)

func (c *Client) Tags(
	_ context.Context,
	_ string,
	_ string,
) ([]*github.RepositoryTag, error) {
	return nil, c.Failure
}
