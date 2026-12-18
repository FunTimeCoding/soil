package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/repository"
)

func (c *Client) ActionRepository(_ context.Context) ([]*repository.Repository, error) {
	return nil, c.Failure
}
