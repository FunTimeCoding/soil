package openbao

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/openbao/issuer"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) PutCertificate(
	x context.Context,
	mount string,
	certificate string,
) (*issuer.Issuer, error) {
	path := join.Slash([]string{mount, constant.SignedPath})
	s, e := c.write(
		x,
		path,
		map[string]any{constant.CertificateField: certificate},
	)

	if e != nil {
		return nil, e
	}

	mapping, _ := s.Data[constant.IssuerKeyField].(map[string]any)

	for identifier, key := range mapping {
		return issuer.New(identifier, fmt.Sprint(key), certificate), nil
	}

	return nil, fmt.Errorf("write %s: no issuer in the answer", path)
}
