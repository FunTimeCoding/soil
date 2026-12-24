package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
)

func (s *Service) PowerStates(x context.Context) ([]*power_state.PowerState, error) {
	return s.store.PowerStates(x)
}
