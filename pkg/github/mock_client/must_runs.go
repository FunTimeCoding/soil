package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/run"
)

func (c *Client) MustRuns(
	x context.Context,
	loadJobs bool,
	verbose bool,
) []*run.Run {
	result, e := c.Runs(x, loadJobs, verbose)
	errors.PanicOnError(e)

	return result
}
