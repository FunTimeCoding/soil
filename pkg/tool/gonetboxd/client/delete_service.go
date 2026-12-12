package client

import "context"

func (c *Client) DeleteService(
	x context.Context,
	identifier int64,
) error {
	r, e := c.client.DeleteServiceWithResponse(x, identifier)

	if e != nil {
		return e
	}

	return noContent("delete service", r.HTTPResponse, r.Body)
}
