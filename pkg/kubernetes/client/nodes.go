package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/operation/list"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/node"
)

func (c *Client) Nodes(x context.Context) ([]*node.Node, error) {
	v, e := list.Node(c.client, x)

	if e != nil {
		return nil, e
	}

	return node.NewSlice(v, c.cluster), nil
}
