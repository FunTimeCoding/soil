package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/run"
)

func (c *Client) FailedRuns(_ context.Context, _ bool) ([]*run.Run, error) {
	return nil, c.Failure
}
