package technitium

import (
	"context"
	"net/url"
)

func (c *Client) post(
	x context.Context,
	path string,
	form url.Values,
) error {
	_, e := c.basic.Post(x, path, form)

	return e
}
