package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/cron_job"
)

func (c *Client) MustCronJobs(_ context.Context, _ string) []*cron_job.Job {
	return nil
}
