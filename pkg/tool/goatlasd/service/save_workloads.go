package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"time"
)

func (s *Service) saveWorkloads(
	x context.Context,
	source string,
	v []*workload.Workload,
) (int64, error) {
	for _, p := range v {
		if e := s.store.SaveWorkload(x, p); e != nil {
			return 0, e
		}
	}

	return s.store.SweepWorkloads(x, source, time.Now().Add(-s.retention))
}
