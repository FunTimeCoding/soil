package mock_client

import (
	"context"
	"k8s.io/api/batch/v1"
)

func (c *Client) TriggerCronJob(
	_ context.Context,
	_ string,
	_ string,
	_ string,
) (*v1.Job, error) {
	return nil, c.Failure
}
