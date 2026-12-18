package store

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func (s *Store) SearchWorkloads(name string) ([]*workload.Workload, error) {
	var result []*workload.Workload
	m := s.mapper.Order(constant.WorkloadOrder)

	if name != "" {
		m = m.Where(
			constant.NameCondition,
			fmt.Sprintf(constant.NamePattern, name),
		)
	}

	return result, m.Find(&result).Error
}
