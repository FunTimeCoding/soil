package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) Authority(
	x context.Context,
	name string,
) (*client.AuthorityResponse, error) {
	r, e := c.client.GetAuthorityWithResponse(x, name)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("read authority", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
