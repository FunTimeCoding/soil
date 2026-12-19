package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
)

func (c *Client) MustPods(x context.Context, f *filter.Filter) []*pod.Pod {
	result, e := c.Pods(x, f)
	errors.PanicOnError(e)

	return result
}
