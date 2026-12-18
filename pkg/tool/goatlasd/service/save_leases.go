package service

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"time"
)

func (s *Service) saveLeases(
	source string,
	v []*lease.Lease,
) (int64, error) {
	for _, p := range v {
		if e := s.store.SaveLease(p); e != nil {
			return 0, e
		}
	}

	return s.store.SweepLeases(source, time.Now().Add(-s.retention))
}
