package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/issue"
)

func (c *Client) SearchIssue(
	_ context.Context,
	_ string,
	_ ...any,
) ([]*issue.Issue, error) {
	return nil, c.Failure
}
