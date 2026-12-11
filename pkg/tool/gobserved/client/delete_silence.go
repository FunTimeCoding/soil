package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
	"net/http"
)

func (c *Client) DeleteSilence(
	x context.Context,
	instance string,
	identifier string,
) error {
	r, e := c.client.DeleteSilenceWithResponse(
		x,
		identifier,
		&client.DeleteSilenceParams{Instance: instanceParameter(instance)},
	)

	if e != nil {
		return e
	}

	if r.StatusCode() != http.StatusNoContent {
		return refusal.New("silence", r.HTTPResponse, r.Body)
	}

	return nil
}
