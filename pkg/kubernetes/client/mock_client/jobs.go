package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/job"
)

func (c *Client) Jobs(_ context.Context, _ string) ([]*job.Job, error) {
	return nil, c.Failure
}
