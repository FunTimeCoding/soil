package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/list"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/filter"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
	"k8s.io/api/core/v1"
)

func (c *Client) Pods(x context.Context, f *filter.Filter) ([]*pod.Pod, error) {
	if f != nil && !f.ContainsCluster(c.cluster) {
		return nil, nil
	}

	namespaces := []string{v1.NamespaceAll}

	if f != nil && len(f.Namespaces) > 0 {
		namespaces = f.Namespaces
	}

	var result []*pod.Pod

	for _, n := range namespaces {
		v, e := list.Pod(c.client, x, n, constant.NodeAll)

		if e != nil {
			return nil, e
		}

		result = append(result, pod.NewSlice(v, c.cluster)...)
	}

	return result, nil
}
