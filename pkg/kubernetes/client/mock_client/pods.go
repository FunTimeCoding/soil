package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
)

func (c *Client) Pods(
	x context.Context,
	_ *filter.Filter,
) ([]*pod.Pod, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	return c.PodList, c.Failure
}
