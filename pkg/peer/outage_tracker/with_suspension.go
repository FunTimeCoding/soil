package outage_tracker

import "github.com/funtimecoding/soil/pkg/face"

func (r *Tracker) WithSuspension(d face.Suspension) *Tracker {
	r.suspension = d

	return r
}
