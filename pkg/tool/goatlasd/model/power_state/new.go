package power_state

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/types/host"
	"time"
)

func New(
	p *host.Host,
	state string,
	since time.Time,
	seenAt time.Time,
) *PowerState {
	return &PowerState{
		State:       state,
		Since:       since,
		Attribution: *attribution.New(p, seenAt),
	}
}
