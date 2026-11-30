package alertmanager

func WithAuthor(name string) Option {
	return func(c *Client) {
		c.author = name
	}
}
