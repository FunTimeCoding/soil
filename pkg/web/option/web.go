package option

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/web/authorization/client"
)

type Web struct {
	Address       string
	ServiceTokens []string
	Issuer        string
	Trust         *x509.CertPool
	Authorization func() *client.Client
}
