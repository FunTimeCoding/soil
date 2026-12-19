package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/job"
)

func (c *Client) MustJob(
	x context.Context,
	namespace string,
	name string,
) *job.Job {
	result, e := c.Job(x, namespace, name)
	errors.PanicOnError(e)

	return result
}
