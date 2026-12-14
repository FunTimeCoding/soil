package sign_in

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func (s *SignIn) WithTrust(roots *x509.CertPool) *SignIn {
	s.pool.Close()
	s.pool = stall_client.New().Trust(roots).Build()

	return s
}
