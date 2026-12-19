package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/node"
)

func (c *Client) MustNodes(x context.Context) []*node.Node {
	result, e := c.Nodes(x)
	errors.PanicOnError(e)

	return result
}
