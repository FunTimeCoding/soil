package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func (s *Store) HostWorkloads(
	kind string,
	name string,
) ([]*workload.Workload, error) {
	var result []*workload.Workload

	return result, s.mapper.Order(constant.WorkloadOrder).Where(
		constant.HostKindCondition,
		kind,
	).Where(constant.HostCondition, name).Find(&result).Error
}
