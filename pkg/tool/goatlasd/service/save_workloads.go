package service

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"time"
)

func (s *Service) saveWorkloads(
	source string,
	v []*workload.Workload,
) (int64, error) {
	for _, p := range v {
		if e := s.store.SaveWorkload(p); e != nil {
			return 0, e
		}
	}

	return s.store.SweepWorkloads(source, time.Now().Add(-s.retention))
}
