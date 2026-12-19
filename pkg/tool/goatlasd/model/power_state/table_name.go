package power_state

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"

func (PowerState) TableName() string {
	return constant.PowerStateTable
}
