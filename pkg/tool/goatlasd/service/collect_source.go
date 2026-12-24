package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/face"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
	"time"
)

func (s *Service) collectSource(
	x context.Context,
	c face.Collector,
	g *host_index.Index,
) *outcome.Outcome {
	started := time.Now()
	v, e := c.Collect(x, g)

	if e != nil {
		return outcome.Failed(c.Source(), time.Since(started), e)
	}

	swept, f := s.saveWorkloads(x, c.Source(), v)

	if f != nil {
		return outcome.Failed(c.Source(), time.Since(started), f)
	}

	return outcome.Workloads(c.Source(), len(v), swept, time.Since(started))
}
