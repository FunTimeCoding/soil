package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/issue"
)

func (c *Client) Issues(_ context.Context) ([]*issue.Issue, error) {
	return nil, c.Failure
}
