package lease

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"

func (Lease) TableName() string {
	return constant.LeaseTable
}
