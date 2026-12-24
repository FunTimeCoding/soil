package power_state

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"time"
)

func New(
	p *host.Host,
	state string,
	startTime time.Time,
	observeTime time.Time,
) *PowerState {
	return &PowerState{
		State:       state,
		StartTime:   startTime,
		Attribution: *attribution.New(p, observeTime),
	}
}
