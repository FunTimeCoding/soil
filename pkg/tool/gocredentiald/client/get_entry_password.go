package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetEntryPassword(
	x context.Context,
	identifier string,
) (string, error) {
	r, e := c.client.GetEntryPasswordWithResponse(x, identifier)

	if e != nil {
		return "", e
	}

	if r.JSON200 == nil {
		return "", refusal.New("entry password", r.HTTPResponse, r.Body)
	}

	return r.JSON200.Password, nil
}
