package mock_client

import "sync"

type state struct {
	calls int
}

type Client struct {
	state
	sync.Mutex
}

func (c *Client) Work() {
	c.calls++
}
