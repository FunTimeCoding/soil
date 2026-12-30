package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) CreateAuthorityKey(
	x context.Context,
	b client.CreateAuthorityKeyJSONRequestBody,
) (*client.AuthorityKey, error) {
	r, e := c.client.CreateAuthorityKeyWithResponse(x, b)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("create authority key", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
