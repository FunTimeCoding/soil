package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/job"
)

func (c *Client) Jobs(
	_ context.Context,
	_ string,
	_ string,
	_ int64,
) ([]*job.Job, error) {
	return nil, c.Failure
}
