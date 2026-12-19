package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/node"
)

func (c *Client) Nodes(_ context.Context) ([]*node.Node, error) {
	return nil, c.Failure
}
