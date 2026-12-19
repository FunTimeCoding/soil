package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/job"
)

func (c *Client) MustJobs(x context.Context, namespace string) []*job.Job {
	result, e := c.Jobs(x, namespace)
	errors.PanicOnError(e)

	return result
}
