package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func (s *Store) HostWorkloads(
	x context.Context,
	kind string,
	name string,
) ([]*workload.Workload, error) {
	var result []*workload.Workload

	return result, s.mapper.WithContext(x).Order(constant.WorkloadOrder).Where(
		constant.HostKindCondition,
		kind,
	).Where(constant.HostCondition, name).Find(&result).Error
}
