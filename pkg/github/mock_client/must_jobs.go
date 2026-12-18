package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/github/job"
)

func (c *Client) MustJobs(
	x context.Context,
	owner string,
	name string,
	run int64,
) []*job.Job {
	result, e := c.Jobs(x, owner, name, run)
	errors.PanicOnError(e)

	return result
}
