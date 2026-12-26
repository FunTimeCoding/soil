package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/served_endpoint"
)

func Endpoint(p client.CertificateEndpoint) *served_endpoint.Endpoint {
	result := served_endpoint.New(p.Target, p.Port)

	if p.Certificate != nil {
		result.Certificate = *p.Certificate
	}

	if p.CertificateNamespace != nil {
		result.CertificateNamespace = *p.CertificateNamespace
	}

	return result
}
