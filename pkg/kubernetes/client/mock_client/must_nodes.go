package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/native/node"
)

func (c *Client) MustNodes(_ context.Context) []*node.Node {
	return nil
}
