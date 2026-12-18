package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/run"
)

func (c *Client) Runs(
	_ context.Context,
	_ bool,
	_ bool,
) ([]*run.Run, error) {
	return nil, c.Failure
}
