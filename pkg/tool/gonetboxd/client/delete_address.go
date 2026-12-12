package client

import "context"

func (c *Client) DeleteAddress(
	x context.Context,
	identifier int64,
) error {
	r, e := c.client.DeleteAddressWithResponse(x, identifier)

	if e != nil {
		return e
	}

	return noContent("delete address", r.HTTPResponse, r.Body)
}
