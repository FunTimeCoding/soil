package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
)

func CertificateEndpoint(
	v *certificate_endpoint.Endpoint,
) *server.CertificateEndpoint {
	result := &server.CertificateEndpoint{
		Source:      v.Source,
		Target:      v.Target,
		Port:        v.Port,
		ObserveTime: v.ObserveTime,
	}

	if v.Certificate != "" {
		result.Certificate = &v.Certificate
		result.CertificateNamespace = &v.CertificateNamespace
	}

	return result
}
