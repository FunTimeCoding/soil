package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func (s *Store) Workloads() ([]*workload.Workload, error) {
	var result []*workload.Workload

	return result, s.mapper.Order(constant.WorkloadOrder).Find(&result).Error
}
