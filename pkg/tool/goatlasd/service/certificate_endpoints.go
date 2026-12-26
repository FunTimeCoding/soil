package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
)

func (s *Service) CertificateEndpoints(
	x context.Context,
) ([]*certificate_endpoint.Endpoint, error) {
	return s.store.CertificateEndpoints(x)
}
