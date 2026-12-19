package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/job"
)

func (c *Client) MustJob(
	_ context.Context,
	_ string,
	_ string,
) *job.Job {
	return nil
}
