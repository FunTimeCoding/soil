package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/update_operation"
	"k8s.io/api/networking/v1"
)

func (c *Client) UpdateNetworkPolicy(x context.Context, np *v1.NetworkPolicy) error {
	return update_operation.NetworkPolicy(c.client, x, np)
}
