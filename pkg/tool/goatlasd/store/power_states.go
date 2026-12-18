package store

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
)

func (s *Store) PowerStates() ([]*power_state.PowerState, error) {
	var result []*power_state.PowerState

	return result, s.mapper.Order(constant.PowerStateOrder).Find(&result).Error
}
