package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/certificate_check"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/served_endpoint"
)

func (s *Service) CheckEndpoint(
	x context.Context,
	p *served_endpoint.Endpoint,
) (*certificate_check.Check, error) {
	return s.CheckCertificate(x, p.Target, p.Port, "", "")
}
