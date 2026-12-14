package stall_client

import "crypto/x509"

func (b *Builder) Trust(roots *x509.CertPool) *Builder {
	b.roots = roots

	return b
}
