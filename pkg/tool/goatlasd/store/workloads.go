package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/workload_filter"
)

func (s *Store) Workloads(
	x context.Context,
	f *workload_filter.Filter,
) ([]*workload.Workload, error) {
	var result []*workload.Workload
	c := f.Criteria()
	m := s.mapper.WithContext(x).Order(constant.WorkloadOrder)

	if c.Host != nil {
		m = m.Where(constant.HostCondition, *c.Host)
	}

	if c.Source != nil {
		m = m.Where(constant.SourceCondition, *c.Source)
	}

	if c.Package != nil {
		m = m.Where(constant.PackageCondition, *c.Package)
	}

	return result, m.Find(&result).Error
}
