package outage_tracker

import "github.com/funtimecoding/soil/pkg/peer/outage_tracker/outage_edge"

func (r *Tracker) Handle(
	name string,
	e error,
	crossed func(*outage_edge.Edge),
	refused func(error),
) {
	result, real := r.Triage(name, e)

	if result != nil {
		crossed(result)
	}

	if real == nil || !r.firstRefusal(name, real) {
		return
	}

	refused(real)
}
