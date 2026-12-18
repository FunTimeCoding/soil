package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/pull_request"
)

func (c *Client) BranchRequest(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) (*pull_request.Request, error) {
	return nil, c.Failure
}
