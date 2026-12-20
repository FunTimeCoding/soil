package certificate_authority

import (
	"crypto/x509"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
)

func usage(kind []constant.CertificateKind) []x509.ExtKeyUsage {
	var result []x509.ExtKeyUsage

	for _, k := range kind {
		result = append(result, constant.LeafUsage[k])
	}

	return result
}
