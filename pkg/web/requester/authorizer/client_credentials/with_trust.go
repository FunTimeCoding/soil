package client_credentials

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func (a *Authorizer) WithTrust(roots *x509.CertPool) *Authorizer {
	a.pool.Close()
	a.pool = stall_client.New().Trust(roots).Build()

	return a
}
