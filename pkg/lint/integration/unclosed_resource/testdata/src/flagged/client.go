package example

type Client struct {
	done chan struct{}
}

func newClient() *Client {
	return &Client{done: make(chan struct{})}
}

func (c *Client) Work() {}

func (c *Client) Close() {
	close(c.done)
}
