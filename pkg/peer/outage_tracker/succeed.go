package outage_tracker

import "github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"

func (r *Tracker) Succeed(name string) *outage_edge.Edge {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	h, present := r.states[name]

	if present && h.Detached {
		h.Detached = false
		h.Reason = ""
	}

	if !present || !h.Unreachable {
		return nil
	}

	h.Unreachable = false
	h.Reason = ""
	h.Reported = false

	return outage_edge.End(name, r.clock().Sub(h.StartTime))
}
