package openbao

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/openbao/issuer"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) Issuers(
	x context.Context,
	mount string,
) ([]*issuer.Issuer, error) {
	identifiers, e := c.keys(
		x,
		join.Slash([]string{mount, constant.IssuersPath}),
	)

	if e != nil {
		return nil, e
	}

	result := make([]*issuer.Issuer, 0, len(identifiers))

	for _, i := range identifiers {
		s, f := c.fetch(x, join.Slash([]string{mount, constant.IssuerPath, i}))

		if f != nil {
			return nil, f
		}

		result = append(
			result,
			issuer.New(
				i,
				field(s, constant.KeyIdentifierField),
				field(s, constant.CertificateField),
			),
		)
	}

	return result, nil
}
