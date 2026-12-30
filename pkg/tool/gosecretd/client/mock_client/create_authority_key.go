package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
)

func (c *Client) CreateAuthorityKey(
	x context.Context,
	b client.CreateAuthorityKeyJSONRequestBody,
) (*client.AuthorityKey, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	r, e := c.Vault.GenerateRequest(x, constant.FixtureMount, b.CommonName)

	if e != nil {
		return nil, e
	}

	return &client.AuthorityKey{Key: r.Key, Request: r.Text}, nil
}
