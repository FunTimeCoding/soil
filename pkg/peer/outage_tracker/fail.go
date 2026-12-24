package outage_tracker

import (
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker/peer_state"
)

func (r *Tracker) Fail(
	name string,
	reason string,
) *outage_edge.Edge {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	h, present := r.states[name]

	if !present {
		h = peer_state.New(name)
		r.states[name] = h
	}

	if h.Unreachable {
		return nil
	}

	h.Unreachable = true
	h.StartTime = r.clock()
	h.Reason = reason

	return outage_edge.Start(name, reason)
}
