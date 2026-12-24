package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
)

func (s *Server) searchResult(x context.Context, name string) ([]*workload.Workload, error) {
	if name == "" {
		return s.service.Workloads(x, workload_filter.New())
	}

	return s.service.SearchWorkloads(x, name)
}
