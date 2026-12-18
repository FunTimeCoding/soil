package service

import "github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"

func (s *Service) PowerStates() ([]*power_state.PowerState, error) {
	return s.store.PowerStates()
}
