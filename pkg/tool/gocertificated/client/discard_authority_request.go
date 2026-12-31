package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
)

func (c *Client) DiscardAuthorityRequest(
	x context.Context,
	name string,
) error {
	r, e := c.client.DeleteAuthorityRequestWithResponse(x, name)

	if e != nil {
		return e
	}

	if r.StatusCode() != http.StatusNoContent {
		return refusal.New("discard authority request", r.HTTPResponse, r.Body)
	}

	return nil
}
