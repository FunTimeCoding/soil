package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"time"
)

func (s *Service) saveLeases(
	x context.Context,
	source string,
	v []*lease.Lease,
) (int64, error) {
	for _, p := range v {
		if e := s.store.SaveLease(x, p); e != nil {
			return 0, e
		}
	}

	return s.store.SweepLeases(x, source, time.Now().Add(-s.retention))
}
