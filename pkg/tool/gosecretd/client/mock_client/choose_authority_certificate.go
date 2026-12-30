package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecretd/generated/client"
)

func (c *Client) ChooseAuthorityCertificate(
	x context.Context,
	b client.ChooseAuthorityCertificateJSONRequestBody,
) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return c.Failure
	}

	issuers, e := c.Vault.Issuers(x, constant.FixtureMount)

	if e != nil {
		return e
	}

	for _, i := range issuers {
		if i.Certificate == b.Certificate && i.Key != "" {
			return c.Vault.SetDefaultIssuer(
				x,
				constant.FixtureMount,
				i.Identifier,
			)
		}
	}

	return not_found.New(constant.IssuerKind, constant.IssuerSought)
}
