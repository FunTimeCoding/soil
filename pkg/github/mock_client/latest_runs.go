package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/run"
)

func (c *Client) LatestRuns(
	_ context.Context,
	_ string,
	repository string,
) ([]*run.Run, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.runs[repository], nil
}
