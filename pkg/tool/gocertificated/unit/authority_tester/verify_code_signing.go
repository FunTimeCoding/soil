package authority_tester

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/authority"
)

func VerifyCodeSigning(
	root *authority.Authority,
	code *authority.Authority,
	leaf *x509.Certificate,
) error {
	roots := x509.NewCertPool()
	roots.AddCert(root.Material().Certificate)
	middle := x509.NewCertPool()
	middle.AddCert(code.Material().Certificate)
	o := x509.VerifyOptions{}
	o.Roots = roots
	o.Intermediates = middle
	o.KeyUsages = []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning}
	_, e := leaf.Verify(o)

	return e
}
