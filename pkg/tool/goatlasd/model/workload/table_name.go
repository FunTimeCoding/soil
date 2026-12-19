package workload

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"

func (Workload) TableName() string {
	return constant.WorkloadTable
}
