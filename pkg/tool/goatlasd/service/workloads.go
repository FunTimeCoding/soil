package service

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
)

func (s *Service) Workloads(
	f *workload_filter.Filter,
) ([]*workload.Workload, error) {
	return s.store.Workloads(f)
}
