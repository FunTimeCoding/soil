package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/cron_job"
)

func (c *Client) MustCronJobs(x context.Context, namespace string) []*cron_job.Job {
	result, e := c.CronJobs(x, namespace)
	errors.PanicOnError(e)

	return result
}
