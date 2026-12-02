package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) Query(
	x context.Context,
	body client.QueryJSONRequestBody,
) (*client.Execution, error) {
	r, e := c.client.QueryWithResponse(x, body)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("run query", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
