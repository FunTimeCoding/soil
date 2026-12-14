package access_token

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func (v *Verifier) WithTrust(roots *x509.CertPool) *Verifier {
	v.pool.Close()
	v.pool = stall_client.New().Trust(roots).Build()

	return v
}
