package flow_tester

import "crypto/x509"

func (o *Tester) Roots() *x509.CertPool {
	return o.server.Certificate().Roots()
}
