package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/container"
)

func (c *Client) Packages(_ context.Context, _ string) ([]*container.Container, error) {
	return nil, c.Failure
}
