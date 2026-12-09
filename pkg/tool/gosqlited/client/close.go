package client

import "github.com/funtimecoding/soil/pkg/face"

func (c *Client) Close() {
	c.requester.Close()
	c.pool.Close()

	if closer, okay := c.authorizer.(face.Closer); okay {
		closer.Close()
	}
}
