package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func (s *Store) MatchingWorkloads(
	place string,
	source string,
	packageName string,
) ([]*workload.Workload, error) {
	var result []*workload.Workload
	m := s.mapper.Order(constant.WorkloadOrder)

	if place != "" {
		m = m.Where(constant.HostCondition, place)
	}

	if source != "" {
		m = m.Where(constant.SourceCondition, source)
	}

	if packageName != "" {
		m = m.Where(constant.PackageCondition, packageName)
	}

	return result, m.Find(&result).Error
}
