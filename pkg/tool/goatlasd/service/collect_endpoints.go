package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
	"time"
)

func (s *Service) collectEndpoints(
	x context.Context,
	c face.EndpointCollector,
) *outcome.Outcome {
	started := time.Now()
	v, e := c.Collect(x)

	if e != nil {
		return outcome.Failed(c.Source(), time.Since(started), e)
	}

	if f := s.store.ReplaceCertificateEndpoints(x, c.Source(), v); f != nil {
		return outcome.Failed(c.Source(), time.Since(started), f)
	}

	return outcome.Endpoints(c.Source(), len(v), time.Since(started))
}
