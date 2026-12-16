package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) DeleteSession(
	x context.Context,
	identifier string,
	params *client.DeleteSessionParams,
) (*client.DeletionResult, error) {
	r, e := c.generated.DeleteSessionWithResponse(x, identifier, params)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("delete session", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
