package instance_client

import "github.com/funtimecoding/soil/pkg/peer"

func (c *Client[C]) Guard() *peer.Guard {
	return c.guard
}
