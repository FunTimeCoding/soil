package trust

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/system"
)

func Read(path string) (*x509.CertPool, error) {
	result := x509.NewCertPool()

	if !result.AppendCertsFromPEM(system.MustReadBytesUnsafe(path)) {
		return nil, not_configured.Format(
			"trust file holds no certificate: %s",
			path,
		)
	}

	return result, nil
}
