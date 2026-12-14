package certificate_tester

import "crypto/x509"

func (c *Certificate) Roots() *x509.CertPool {
	return c.roots
}
