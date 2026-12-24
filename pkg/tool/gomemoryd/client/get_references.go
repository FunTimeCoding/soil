package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetReferences(
	x context.Context,
	prefixes []string,
) ([]client.PathReference, error) {
	r, e := c.client.GetReferencesWithResponse(
		x,
		&client.GetReferencesParams{Prefix: prefixes},
	)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("references", r.HTTPResponse, r.Body)
	}

	return *r.JSON200, nil
}
