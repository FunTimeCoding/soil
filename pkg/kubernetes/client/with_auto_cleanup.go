package client

func WithAutoCleanup(v bool) Option {
	return func(c *Client) {
		c.autoCleanup = v
	}
}
