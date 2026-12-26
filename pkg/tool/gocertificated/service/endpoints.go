package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/types/served_endpoint"
)

func (s *Service) Endpoints(
	x context.Context,
) ([]*served_endpoint.Endpoint, error) {
	v, e := peer.Guarded(x, s.atlasGuard, s.atlas.ListCertificateEndpoints)

	if e != nil {
		return nil, e
	}

	result := make([]*served_endpoint.Endpoint, 0, len(v))

	for _, p := range v {
		result = append(result, convert.Endpoint(p))
	}

	return result, nil
}
