package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/certificate_endpoint"
)

func (s *Store) CertificateEndpoints(
	x context.Context,
) ([]*certificate_endpoint.Endpoint, error) {
	var result []*certificate_endpoint.Endpoint

	return result, s.mapper.WithContext(x).
		Order(constant.CertificateEndpointOrder).
		Find(&result).Error
}
