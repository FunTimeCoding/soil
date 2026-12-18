package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/run"
)

func (c *Client) ProjectRuns(
	_ context.Context,
	_ string,
	_ string,
) ([]*run.Run, error) {
	return nil, c.Failure
}
