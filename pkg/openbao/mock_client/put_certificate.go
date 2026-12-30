package mock_client

import (
	"context"
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/openbao/issuer"
)

func (c *Client) PutCertificate(
	_ context.Context,
	mount string,
	certificate string,
) (*issuer.Issuer, error) {
	if e := c.refused(); e != nil {
		return nil, e
	}

	n := c.mounted(mount)

	for _, i := range n.Issuer {
		if i.Certificate == certificate {
			return i, nil
		}
	}

	block, _ := pem.Decode([]byte(certificate))
	parsed, f := x509.ParseCertificate(block.Bytes)
	errors.Panic(f)
	key := ""

	for identifier, k := range n.Key {
		public, okay := k.Public().(interface{ Equal(crypto.PublicKey) bool })

		if okay && public.Equal(parsed.PublicKey) {
			key = identifier
		}
	}

	n.Count++
	result := issuer.New(fmt.Sprintf("issuer-%d", n.Count), key, certificate)
	n.Issuer = append(n.Issuer, result)

	if n.Chosen == "" {
		n.Chosen = result.Identifier
	}

	return result, nil
}
