package web

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
)

func (s *Server) searchResult(name string) ([]*workload.Workload, error) {
	if name == "" {
		return s.service.Workloads(workload_filter.New())
	}

	return s.service.SearchWorkloads(name)
}
