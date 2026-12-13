package presence

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/attribution"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/place"
	"time"
)

func New(
	p *place.Place,
	state string,
	since time.Time,
	seenAt time.Time,
) *Presence {
	return &Presence{
		State:       state,
		Since:       since,
		Attribution: *attribution.New(p, seenAt),
	}
}
