package outage_tracker

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/peer_state"
	"time"
)

func New(r face.Reporter) *Tracker {
	return &Tracker{
		states:   map[string]*peer_state.State{},
		refused:  map[string]bool{},
		reporter: r,
		clock:    time.Now,
	}
}
