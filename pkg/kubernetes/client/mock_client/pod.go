package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/pod"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"k8s.io/api/core/v1"
)

func (c *Client) Pod(
	_ context.Context,
	namespace string,
	name string,
) (*pod.Pod, error) {
	c.mutex.Lock()
	c.lookups = append(c.lookups, join.Slash([]string{namespace, name}))
	c.mutex.Unlock()

	if c.podError != nil {
		return nil, c.podError
	}

	if !c.pods[name] {
		return nil, nil
	}

	return pod.New(
		&v1.Pod{Namespace: namespace, Name: name},
		constant.ServiceAccountCluster,
	), nil
}
