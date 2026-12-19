package outage_tracker

import "github.com/funtimecoding/soil/pkg/peer/outage_tracker/peer_state"

func (r *Tracker) Down(name string) (bool, *peer_state.State) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	h, present := r.states[name]

	if !present || !h.Down {
		return false, nil
	}

	copied := *h

	return true, &copied
}
