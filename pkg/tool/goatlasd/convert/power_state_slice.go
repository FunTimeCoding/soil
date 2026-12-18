package convert

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
)

func PowerStateSlice(v []*power_state.PowerState) []server.PowerState {
	result := []server.PowerState{}

	for _, e := range v {
		result = append(result, *PowerState(e))
	}

	return result
}
