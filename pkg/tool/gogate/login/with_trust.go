package login

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func (s *Client) WithTrust(roots *x509.CertPool) *Client {
	s.pool.Close()
	s.pool = stall_client.New().Trust(roots).Build()

	return s
}
