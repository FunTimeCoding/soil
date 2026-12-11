package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) PostSilence(
	x context.Context,
	instance string,
	v client.SilenceRequest,
) (string, error) {
	r, e := c.client.PostSilenceWithResponse(
		x,
		&client.PostSilenceParams{Instance: instanceParameter(instance)},
		v,
	)

	if e != nil {
		return "", e
	}

	if r.JSON201 == nil {
		return "", refusal.New("silence", r.HTTPResponse, r.Body)
	}

	return r.JSON201.Identifier, nil
}
