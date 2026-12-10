package basic

import (
	"context"
	"net/url"
)

func (c *Client) Get(
	x context.Context,
	path string,
	query map[string]string,
	out any,
) error {
	values := url.Values{}

	for k, v := range query {
		values.Set(k, v)
	}

	return c.GetValues(x, path, values, out)
}
