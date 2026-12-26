package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/kubernetes/client/refusal"
)

func (c *Client) Reachable(x context.Context) error {
	_, e := c.client.Discovery().ServerVersionWithContext(x)

	return refusal.Classify(e)
}
