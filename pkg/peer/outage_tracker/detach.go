package outage_tracker

import "github.com/funtimecoding/soil/pkg/peer/outage_tracker/peer_state"

func (r *Tracker) detach(
	name string,
	reason string,
) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	h, present := r.states[name]

	if !present {
		h = peer_state.New(name)
		r.states[name] = h
	}

	if h.Detached {
		return
	}

	h.Detached = true
	h.Unreachable = false
	h.Reported = false
	h.StartTime = r.clock()
	h.Reason = reason
}
