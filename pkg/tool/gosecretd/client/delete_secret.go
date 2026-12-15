package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) DeleteSecret(
	x context.Context,
	p *client.DeleteSecretParams,
) (*client.SecretPath, error) {
	r, e := c.client.DeleteSecretWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("delete secret", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
