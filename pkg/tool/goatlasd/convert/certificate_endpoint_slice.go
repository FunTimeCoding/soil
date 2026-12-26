package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
)

func CertificateEndpointSlice(
	v []*certificate_endpoint.Endpoint,
) []server.CertificateEndpoint {
	result := []server.CertificateEndpoint{}

	for _, e := range v {
		result = append(result, *CertificateEndpoint(e))
	}

	return result
}
