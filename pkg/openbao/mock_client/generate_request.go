package mock_client

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/openbao/key_request"
)

func (c *Client) GenerateRequest(
	_ context.Context,
	mount string,
	commonName string,
) (*key_request.Request, error) {
	if e := c.refused(); e != nil {
		return nil, e
	}

	k, f := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	errors.Panic(f)
	b, g := x509.CreateCertificateRequest(
		rand.Reader,
		&x509.CertificateRequest{Subject: pkix.Name{CommonName: commonName}},
		k,
	)
	errors.Panic(g)
	n := c.mounted(mount)
	n.Count++
	identifier := fmt.Sprintf("key-%d", n.Count)
	n.Key[identifier] = k

	return key_request.New(
		string(
			pem.EncodeToMemory(
				&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: b},
			),
		),
		identifier,
	), nil
}
