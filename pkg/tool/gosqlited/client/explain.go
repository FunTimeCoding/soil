package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) Explain(
	x context.Context,
	body client.ExplainJSONRequestBody,
) (*client.QueryResult, error) {
	r, e := c.client.ExplainWithResponse(x, body)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("explain query", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
