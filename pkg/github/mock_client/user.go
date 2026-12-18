package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/user"
)

func (c *Client) User(_ context.Context) (*user.User, error) {
	return nil, c.Failure
}
