package outage_tracker

import "github.com/funtimecoding/soil/pkg/errors/classify"

func (r *Tracker) Reportable(e error) bool {
	return !r.Claimed() || classify.Reportable(e)
}
