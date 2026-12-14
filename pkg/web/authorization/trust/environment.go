package trust

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/system/environment"
	"github.com/funtimecoding/soil/pkg/web/constant"
)

func Environment() *x509.CertPool {
	path := environment.Optional(constant.AuthorizationTrustFileEnvironment)

	if path == "" {
		return nil
	}

	result, e := Read(path)
	errors.PanicOnError(e)

	return result
}
