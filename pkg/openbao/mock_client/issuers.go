package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/issuer"
	"slices"
)

func (c *Client) Issuers(
	_ context.Context,
	mount string,
) ([]*issuer.Issuer, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return slices.Clone(c.mounted(mount).Issuer), nil
}
