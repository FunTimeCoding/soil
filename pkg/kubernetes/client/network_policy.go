package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/get"
	"k8s.io/api/networking/v1"
)

func (c *Client) NetworkPolicy(
	x context.Context,
	namespace string,
	name string,
) (*v1.NetworkPolicy, error) {
	return get.NetworkPolicy(c.client, x, namespace, name)
}
