package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
)

func (c *Client) DeleteAuthorityKey(
	x context.Context,
	key string,
) error {
	r, e := c.client.DeleteAuthorityKeyWithResponse(x, key)

	if e != nil {
		return e
	}

	if r.StatusCode() != http.StatusNoContent {
		return refusal.New("delete authority key", r.HTTPResponse, r.Body)
	}

	return nil
}
