package mock_client

import (
	"context"
	"github.com/google/go-github/v93/github"
)

func (c *Client) Notifications(_ context.Context) ([]*github.Notification, error) {
	return nil, c.Failure
}
