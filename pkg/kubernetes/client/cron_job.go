package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/get"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/cron_job"
)

func (c *Client) CronJob(
	x context.Context,
	namespace string,
	name string,
) (*cron_job.Job, error) {
	result, e := get.CronJob(c.client, x, namespace, name)

	if e != nil {
		return nil, e
	}

	return cron_job.New(result, c.cluster), nil
}
