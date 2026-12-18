package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/repository"
)

func (c *Client) SearchRepository(
	_ context.Context,
	_ string,
	_ ...any,
) ([]*repository.Repository, error) {
	return nil, c.Failure
}
