package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
)

func PowerState(v *power_state.PowerState) *server.PowerState {
	return &server.PowerState{
		HostKind:       v.HostKind,
		HostIdentifier: v.HostIdentifier,
		HostName:       v.HostName,
		State:          v.State,
		StartTime:      v.StartTime,
		ObserveTime:    v.ObserveTime,
	}
}
