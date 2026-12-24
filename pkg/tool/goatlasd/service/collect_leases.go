package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/domain/host_index"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/outcome"
	"time"
)

func (s *Service) collectLeases(
	x context.Context,
	g *host_index.Index,
) *outcome.Outcome {
	started := time.Now()
	v, e := s.lease.Collect(x, g)

	if e != nil {
		return outcome.Failed(constant.SourceLease, time.Since(started), e)
	}

	swept, f := s.saveLeases(x, constant.SourceLease, v)

	if f != nil {
		return outcome.Failed(constant.SourceLease, time.Since(started), f)
	}

	return outcome.Leases(
		constant.SourceLease,
		len(v),
		swept,
		time.Since(started),
	)
}
