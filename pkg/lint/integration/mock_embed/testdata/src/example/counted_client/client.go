package counted_client

import "example/mock_client"

type Client struct {
	*mock_client.Client
	Works int
}

func (c *Client) Work() {
	c.Works++
	c.Client.Work()
}
