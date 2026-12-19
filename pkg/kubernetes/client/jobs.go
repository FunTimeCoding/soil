package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/list"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/job"
)

func (c *Client) Jobs(x context.Context, namespace string) ([]*job.Job, error) {
	result, e := list.Job(c.client, x, namespace, "")

	if e != nil {
		return nil, e
	}

	return job.NewSlice(result, c.cluster), nil
}
