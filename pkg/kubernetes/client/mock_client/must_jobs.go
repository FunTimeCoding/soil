package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/job"
)

func (c *Client) MustJobs(_ context.Context, _ string) []*job.Job {
	return nil
}
