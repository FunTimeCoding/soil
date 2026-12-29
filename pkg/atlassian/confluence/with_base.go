package confluence

import "github.com/funtimecoding/soil/pkg/web/locator"

func WithBase(base *locator.Locator) Option {
	return func(c *Client) {
		c.base = base
	}
}
