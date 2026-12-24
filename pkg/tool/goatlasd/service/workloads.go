package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
)

func (s *Service) Workloads(
	x context.Context,
	f *workload_filter.Filter,
) ([]*workload.Workload, error) {
	return s.store.Workloads(x, f)
}
