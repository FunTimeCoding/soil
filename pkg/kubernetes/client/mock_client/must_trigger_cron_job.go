package mock_client

import (
	"context"
	"k8s.io/api/batch/v1"
)

func (c *Client) MustTriggerCronJob(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) *v1.Job {
	return nil
}
