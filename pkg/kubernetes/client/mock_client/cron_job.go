package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/cron_job"
)

func (c *Client) CronJob(
	_ context.Context,
	_ string,
	_ string,
) (*cron_job.Job, error) {
	return nil, c.Failure
}
