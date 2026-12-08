package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) DeleteSecretValue(
	x context.Context,
	p *client.DeleteSecretValueParams,
) (*client.SecretKeys, error) {
	r, e := c.client.DeleteSecretValueWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("remove secret key", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
