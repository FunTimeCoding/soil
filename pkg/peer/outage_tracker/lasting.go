package outage_tracker

import (
	"github.com/funtimecoding/soil/pkg/peer/constant"
	"github.com/funtimecoding/soil/pkg/peer/outage"
)

func (r *Tracker) lasting(
	name string,
	e error,
) *outage.OutageError {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	h, present := r.states[name]

	if !present || !h.Down || h.Reported {
		return nil
	}

	if r.suspension != nil {
		if w := r.suspension.Resumed(); w.After(h.Since) {
			h.Since = w
		}
	}

	took := r.clock().Sub(h.Since)

	if took < constant.Lasting {
		return nil
	}

	h.Reported = true

	return outage.New(name, h.Since, took, e)
}
