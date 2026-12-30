package authority_tester

import (
	"crypto/rand"
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/certificate_authority"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/material"
)

func NewForgedRoot() *certificate_authority.Authority {
	named := NewRoot().Material()
	signer := NewRoot().Material()
	b, e := x509.CreateCertificate(
		rand.Reader,
		named.Certificate,
		signer.Certificate,
		named.Key.Public(),
		signer.Key,
	)
	errors.Panic(e)
	c, f := x509.ParseCertificate(b)
	errors.Panic(f)

	return certificate_authority.New(material.New(c, named.Key))
}
