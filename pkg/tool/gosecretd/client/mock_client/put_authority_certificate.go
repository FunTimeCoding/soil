package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
)

func (c *Client) PutAuthorityCertificate(
	x context.Context,
	b client.PutAuthorityCertificateJSONRequestBody,
) (*client.AuthorityCertificateKey, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	i, e := c.Vault.PutCertificate(x, constant.FixtureMount, b.Certificate)

	if e != nil {
		return nil, e
	}

	return &client.AuthorityCertificateKey{Key: i.Key}, nil
}
