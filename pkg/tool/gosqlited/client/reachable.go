package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/reachable_probe"
)

func (c *Client) Reachable(x context.Context) error {
	return reachable_probe.Probe(x, c.requester)
}
