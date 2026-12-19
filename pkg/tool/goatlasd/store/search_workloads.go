package store

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
)

func (s *Store) SearchWorkloads(name string) ([]*workload.Workload, error) {
	var result []*workload.Workload

	return result, s.mapper.Order(constant.WorkloadOrder).Where(
		constant.NameCondition,
		fmt.Sprintf(constant.NamePattern, name),
	).Find(&result).Error
}
