package certificate_tester

import (
	"crypto/tls"
	"crypto/x509"
	"testing"
)

type Certificate struct {
	pair  tls.Certificate
	roots *x509.CertPool
	t     *testing.T
}
