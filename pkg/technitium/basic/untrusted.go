package basic

import "github.com/funtimecoding/soil/pkg/web/stall_client"

func (c *Client) Untrusted() {
	c.requester.WithPool(stall_client.New().Untrusted().Build())
}
